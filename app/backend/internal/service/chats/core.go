package chats

import (
	"api/internal/dao/chatd"
	"api/internal/frameworks/db"
	"api/internal/frameworks/obj"
	"api/internal/frameworks/realtime"
	"api/internal/frameworks/realtime/presence"
	"api/internal/frameworks/utils/slicetool"
	"api/internal/model"
	"api/internal/model/entity"
	"api/internal/service/users"
	"api/internal/utils/convtool"
	"context"
	"runtime"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/panjf2000/ants/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type ChatService interface {
	GetMemberList(ctx *db.Context, room string) ([]*model.Member, error)
	GetRoomInfo(ctx context.Context, room string) (*model.RoomInfoResponse, error)
	WriteMessage(ctx context.Context, roomName string, userId string, message string) (ResultOfWriteMessage, error)
	GetHistory(ctx context.Context, request *model.ChatHistoryRequest) (model.ChatHistoryResponse, error)
}

type chatService struct {
	logger                    *zap.Logger
	chatMessageDao            chatd.ChatMessageDao
	chatRoomDao               chatd.ChatRoomDao
	workTracker               obj.WorkTracker
	writeChatMessageCoroutine *ants.Pool
	userNameResolver          users.NameResolver
	directory                 realtime.Directory // presence queries only
}

func (c *chatService) GetMemberList(ctx *db.Context, room string) ([]*model.Member, error) {
	users, err := c.chatRoomDao.GetUserList(ctx.GetGorm(), room)
	if err != nil {
		return nil, err
	}

	// online members across all nodes
	online, err := c.directory.GroupMembers(ctx, room)
	if err != nil {
		return nil, err
	}
	onlineByUser := make(map[string]presence.Member, len(online))
	for _, m := range online {
		onlineByUser[m.Identity] = m
	}

	members := make([]*model.Member, 0, len(users))
	for _, user := range users {
		var member model.Member
		c.setMemberModelByUserEntity(&member, user)
		if m, ok := onlineByUser[user.Id]; ok {
			c.setMemberModelByPresence(&member, m)
		}
		members = append(members, &member)
	}
	return members, nil
}

func (c *chatService) GetRoomInfo(ctx context.Context, room string) (*model.RoomInfoResponse, error) {
	count, err := c.directory.GroupCount(ctx, room)
	if err != nil {
		return nil, err
	}
	return &model.RoomInfoResponse{
		Room:        room,
		MemberCount: count,
		MaxMembers:  MaxRoomMembers,
	}, nil
}

func (c *chatService) WriteMessage(ctx context.Context, roomName string, userId string, message string) (ResultOfWriteMessage, error) {

	state := obj.NewWorkState()
	c.workTracker.Track(state)
	messageId := bson.NewObjectID()
	createdAt := time.Now()

	// The write runs after the handler returns, so it must not use the
	// session's context: that is cancelled when the client disconnects (or is
	// kicked), and a message already broadcast to the room would then be
	// missing from the history.
	writeCtx := context.WithoutCancel(ctx)

	if err := c.writeChatMessageCoroutine.Submit(func() {
		defer state.Close()
		ctx, cancel := context.WithTimeout(writeCtx, writeMessageTimeout)
		defer cancel()
		room, err := c.chatRoomDao.GetRoom(roomName)
		if err != nil {
			c.logger.Error("write chat message error", zap.Error(err))
			return
		}
		if err := c.chatMessageDao.AppendMessage(ctx, entity.NewChatMessage(messageId, room.Id, userId, message, createdAt)); err != nil {
			c.logger.Error("write chat message error", zap.Error(err))
		}
	}); err != nil {
		state.Close()
		return ResultOfWriteMessage{}, errors.WithStack(err)
	}

	return ResultOfWriteMessage{MessageId: messageId, CreatedAt: createdAt}, nil
}

func (s *chatService) GetHistory(ctx context.Context, request *model.ChatHistoryRequest) (model.ChatHistoryResponse, error) {

	limit := request.Limit
	if limit <= 0 {
		limit = DefaultHistoryCount
	} else if limit > MaxHistoryCount {
		limit = MaxHistoryCount
	}

	room, err := s.chatRoomDao.GetRoom(request.Room)
	if err != nil {
		return model.ChatHistoryResponse{}, err
	}

	var cursor *chatd.HistoryCursor
	if request.Cursor != nil {
		var err error
		if cursor, err = convtool.ConvChatDaoHistroyCursor(request.Cursor); err != nil {
			return model.ChatHistoryResponse{}, err
		}
	}

	page, err := s.chatMessageDao.GetHistory(ctx, room.Id, limit, cursor)
	if err != nil {
		return model.ChatHistoryResponse{}, err
	}

	if len(page.Messages) > 0 {
		userIds := slicetool.MapUnique(page.Messages, func(m *entity.ChatMessage) string {
			return m.UserId
		})

		nameMap, err := s.userNameResolver.ResolveNames(ctx, userIds...)
		if err != nil {
			return model.ChatHistoryResponse{}, err
		}

		return convtool.ConvChatHistoryResponse(page, nameMap), nil
	}
	return model.ChatHistoryResponse{}, nil
}

func NewChatService(logger *zap.Logger, chatRoomDao chatd.ChatRoomDao, chatMessageDao chatd.ChatMessageDao, workTracker obj.WorkTracker, userNameResolver users.NameResolver, directory realtime.Directory) (ChatService, error) {
	name := "chat_service"
	svc := &chatService{
		workTracker:      workTracker,
		chatRoomDao:      chatRoomDao,
		chatMessageDao:   chatMessageDao,
		userNameResolver: userNameResolver,
		directory:        directory,
		logger:           logger.Named(name),
	}
	var err error
	if svc.writeChatMessageCoroutine, err = ants.NewPool(runtime.NumCPU(), ants.WithMaxBlockingTasks(10000)); err != nil {
		return nil, err
	}

	return svc, err
}

func (c *chatService) setMemberModelByPresence(member *model.Member, m presence.Member) {
	member.Session = m.SessionID
	member.Online = true
	member.JoinedAt = m.ConnectedAt.Unix()
}

func (c *chatService) setMemberModelByUserEntity(member *model.Member, user *entity.User) {
	member.Id = user.Id
	member.Name = user.Name
}
