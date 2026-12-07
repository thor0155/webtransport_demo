package handler

import (
	"api/internal/frameworks/db"
	"api/internal/frameworks/errorx"
	"api/internal/frameworks/realtime"
	"api/internal/middleware"
	"api/internal/model"
	"api/internal/protocol"
	"api/internal/service/auths"
	"api/internal/service/chats"
	"api/internal/utils/codectool"
	"api/internal/utils/sessiontool"
	"context"
	"strings"
	"unicode/utf8"

	"github.com/cockroachdb/errors"
	"go.uber.org/zap"
)

type chatController struct {
	logger      *zap.Logger
	chatService chats.ChatService
	mysql       db.MysqlDB
	redis       db.RedisDB
}

func NewChatController(
	logger *zap.Logger, authService auths.AuthService, chatService chats.ChatService,
	mysql db.MysqlDB, redis db.RedisDB) *chatController {
	return &chatController{
		logger:      logger.Named("chat-controller"),
		chatService: chatService,
		mysql:       mysql,
		redis:       redis,
	}
}

func (c *chatController) Register(router *realtime.Router) {
	router.OnDisconnected(c.leave)
	router.OnStream(protocol.RequestTypeChat, middleware.RealtimeErrorReply, c.handleChat)
	router.OnStream(protocol.RequestTypePing, c.handlePing)
	router.OnStream(protocol.RequestTypeChatHistory, middleware.RealtimeErrorReply, c.handleGetHistory)
}

func (c *chatController) handleGetHistory(ctx realtime.Context) error {

	requestPayload := ctx.Payload()

	var request model.ChatHistoryRequest
	if err := codectool.Decode(requestPayload, &request); err != nil {
		return errorx.WithCode(err, protocol.ErrorCodeGetHistoryFailure)
	}
	if request.Room == "" {
		return errorx.NewCodeError(protocol.ErrorCodeGetHistoryFailure, "room is empty")
	}
	// Only members of a room may read its history.
	if !ctx.Session().InGroup(request.Room) {
		return errorx.NewCodeError(protocol.ErrorCodeGetHistoryFailure, "room not found")
	}

	dbCtx := db.NewContext(ctx).WithRedis(c.redis.Client()).WithGorm(c.mysql.Session())

	response, err := c.chatService.GetHistory(dbCtx, &request)
	if err != nil {
		return errorx.WithCode(err, protocol.ErrorCodeGetHistoryFailure)
	}

	c.logger.Debug("handleGetHistory",
		zap.String("room", request.Room),
		zap.Int("limit", request.Limit),
		zap.Any("cursor", request.Cursor),
		zap.Int("messageCount", len(response.Messages)),
		zap.Any("nextCursor", response.NextCursor))

	if responsePayload, err := codectool.Encode(response); err != nil {
		return errorx.WithCode(err, protocol.ErrorCodeGetHistoryFailure)
	} else {
		return ctx.Reply(protocol.ResponseTypeChatHistory, responsePayload)
	}
}

func (c *chatController) leave(ctx context.Context, hub realtime.Hub, session realtime.Session, _ realtime.DisconnectReason) error {

	rooms := session.Groups()
	if len(rooms) == 0 {
		return nil
	}

	// who leaved
	data, err := codectool.EncodeLeavedMember(session.ID(), session.Identity())
	if err != nil {
		return err
	}

	var errs error
	for _, room := range rooms {
		if err := hub.PublishGroup(ctx, room, protocol.ResponseTypeLeave, data, realtime.WithExclude(session.ID())); err != nil {
			errs = errors.CombineErrors(errs, err)
			continue
		}
		if err := hub.LeaveGroup(ctx, room, session); err != nil {
			errs = errors.CombineErrors(errs, err)
			continue
		}
		if err := c.publishRoomInfo(ctx, hub, room); err != nil {
			errs = errors.CombineErrors(errs, err)
		}
	}
	return errs
}

func (c *chatController) publishRoomInfo(ctx context.Context, hub realtime.Hub, room string) error {
	info, err := c.chatService.GetRoomInfo(ctx, room)
	if err != nil {
		return err
	}
	data, err := codectool.Encode(info)
	if err != nil {
		return err
	}
	return hub.PublishGroup(ctx, room, protocol.ResponseTypeRoomInfo, data)
}

func (c *chatController) handleChat(ctx realtime.Context) error {

	var request model.ChatMessageRequest
	if err := codectool.Decode(ctx.Payload(), &request); err != nil {
		return err
	}

	session := ctx.Session()
	if !session.InGroup(request.Room) {
		return errors.New("room not found")
	}
	if strings.TrimSpace(request.Text) == "" {
		return errors.New("message is empty")
	}
	if utf8.RuneCountInString(request.Text) > chats.MaxMessageLength {
		return errors.Newf("message is longer than %d characters", chats.MaxMessageLength)
	}

	dbCtx := db.WithGorm(ctx, c.mysql.Session())

	user := sessiontool.GetUser(session)
	result, err := c.chatService.WriteMessage(dbCtx, request.Room, user.Id, request.Text)
	if err != nil {
		return err
	}

	b, err := codectool.EncodeChatMessage(&user, result.MessageId.Hex(), request.Text, result.CreatedAt)
	if err != nil {
		return err
	}

	// delivered to members on every node
	return ctx.Hub().PublishGroup(ctx, request.Room, protocol.ResponseTypeChat, b)
}

func (c *chatController) handlePing(ctx realtime.Context) error {
	return ctx.Reply(protocol.ResponseTypePong, nil)
}
