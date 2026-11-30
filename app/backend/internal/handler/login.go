package handler

import (
	"api/internal/frameworks/db"
	"api/internal/frameworks/realtime"
	"api/internal/middleware"
	"api/internal/model"
	"api/internal/protocol"
	"api/internal/service/auths"
	"api/internal/service/chats"
	"api/internal/utils/codectool"
	"api/internal/utils/sessiontool"
	"context"

	"github.com/cockroachdb/errors"
	"go.uber.org/zap"
)

type loginController struct {
	logger      *zap.Logger
	authService auths.AuthService
	chatService chats.ChatService
	mysql       db.MysqlDB
}

func NewLoginController(
	logger *zap.Logger, authService auths.AuthService, chatService chats.ChatService, mysql db.MysqlDB) *loginController {
	return &loginController{
		logger:      logger.Named("login-controller"),
		authService: authService,
		chatService: chatService,
		mysql:       mysql,
	}
}

func (ctrl *loginController) Register(router *realtime.Router) {
	router.OnConnected(middleware.RealtimeErrorReply, ctrl.handshake)
}

func (ctrl *loginController) handshake(ctx realtime.Context) error {

	if ctx.Type() != protocol.RequestTypeHello {
		return realtime.Terminate(errors.Newf("first message must be hello. not type %d", ctx.Type()))
	}

	session := ctx.Session()
	hub := ctx.Hub()
	dbCtx := db.NewContext(ctx).WithGorm(ctrl.mysql.Session())

	room, err := ctrl.handleWelcome(dbCtx, ctx, ctx.Payload())
	if err != nil {
		return realtime.Terminate(err)
	}

	// notify a member list
	if err := ctrl.handleMembers(dbCtx, ctx, room); err != nil {
		return realtime.Terminate(err)
	}

	// notify a member joined
	if err := ctrl.handleJoin(ctx, hub, session, room); err != nil {
		return realtime.Terminate(err)
	}

	// notify a info of room
	if err := ctrl.handleRoomInfo(ctx, hub, room); err != nil {
		return realtime.Terminate(err)
	}

	return nil
}

func (ctrl *loginController) handleRoomInfo(ctx context.Context, hub realtime.Hub, room string) error {
	info, err := ctrl.chatService.GetRoomInfo(ctx, room)
	if err != nil {
		return err
	}
	data, err := codectool.Encode(info)
	if err != nil {
		return err
	}
	return hub.PublishGroup(ctx, room, protocol.ResponseTypeRoomInfo, data)
}

func (ctrl *loginController) handleWelcome(dbCtx *db.Context, ctx realtime.Context, request []byte) (string, error) {

	var hello model.HelloRequest
	if err := codectool.Decode(request, &hello); err != nil {
		return "", err
	}

	if hello.Room == "" {
		return "", errors.New("room required")
	}
	if hello.Id == "" {
		return "", errors.New("user id required")
	}

	session := ctx.Session()
	if _, err := ctrl.authService.Login(dbCtx, session, hello); err != nil {
		return "", err
	}

	payload := model.WelcomeResponse{
		UserId:  session.Identity(),
		Session: session.ID(),
	}

	data, err := codectool.Encode(payload)
	if err != nil {
		return "", err
	}

	return hello.Room, ctx.ReplySync(protocol.ResponseTypeWelcome, data)
}

func (ctrl *loginController) handleJoin(ctx context.Context, hub realtime.Hub, s realtime.Session, room string) error {

	user := sessiontool.GetUser(s)
	data, err := codectool.EncodeJoinedMember(&user, s.ID(), true, s.ConnectedAt())
	if err != nil {
		return err
	}
	return hub.PublishGroup(ctx, room, protocol.ResponseTypeJoin, data)
}

func (ctrl *loginController) handleMembers(dbCtx *db.Context, ctx realtime.Context, room string) error {

	members, err := ctrl.chatService.GetMemberList(dbCtx, room)
	if err != nil {
		return err
	}

	data, err := codectool.Encode(model.Members{
		Members: members,
	})
	if err != nil {
		return err
	}

	return ctx.ReplySync(protocol.ResponseTypeMembers, data)
}
