package auths

import (
	"api/internal/dao/chatd"
	"api/internal/dao/userd"
	"api/internal/frameworks/db"
	"api/internal/frameworks/realtime"
	"api/internal/model"
	"api/internal/model/entity"
	"api/internal/utils/sessiontool"
	"context"

	"gorm.io/gorm"
)

type AuthService interface {
	Login(ctx *db.Context, session realtime.Session, hello model.HelloRequest) (*entity.User, error)
}

type authService struct {
	hub         realtime.Hub
	userDao     userd.UserDao
	chatRoomDao chatd.ChatRoomDao
}

// Login implements [AuthService].
func (a *authService) Login(ctx *db.Context, session realtime.Session, hello model.HelloRequest) (*entity.User, error) {
	// The latest login wins: kick the user's other sessions on any node. This
	// also clears a session left behind by a lost connection (the server has
	// not noticed yet) or a crashed node (presence entry not expired yet), so
	// a reconnect is never refused as a duplicate login.
	if err := a.kickOtherSessions(ctx, session, hello.Id); err != nil {
		return nil, err
	}

	var err error
	user := &entity.User{}
	if err = ctx.GetGorm().Transaction(func(tx *gorm.DB) error {

		// Use tx, not ctx.GetGorm(): only statements on tx are part of the
		// transaction and roll back together.
		user, err = a.userDao.MustGetUser(tx, hello.Id, hello.Name)
		if err != nil {
			return err
		}

		if _, err := a.chatRoomDao.CreateRoomAndUserList(tx, hello.Room, user.Id); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	sessiontool.SetUser(session, model.User{Id: user.Id, Name: user.Name})
	if err := session.BindIdentity(ctx, user.Id); err != nil {
		return nil, err
	}
	if err := a.hub.JoinGroup(ctx, hello.Room, session); err != nil {
		return nil, err
	}

	return user, nil
}

// kickOtherSessions kicks every session of identity except current. A kick
// to a session that no longer exists (stale presence entry) is a no-op; its
// entry expires with the presence TTL.
func (a *authService) kickOtherSessions(ctx context.Context, current realtime.Session, identity string) error {
	others, err := a.hub.UserSessions(ctx, identity)
	if err != nil {
		return err
	}
	for _, m := range others {
		if m.SessionID == current.ID() {
			continue
		}
		if err := a.hub.Kick(ctx, m.SessionID, kickReasonLoggedInElsewhere); err != nil {
			return err
		}
	}
	return nil
}

// kickReasonLoggedInElsewhere is shown to the client whose session was replaced.
const kickReasonLoggedInElsewhere = "logged in from another connection"

func NewAuthService(hub realtime.Hub, userDao userd.UserDao, chatRoomDao chatd.ChatRoomDao) AuthService {
	return &authService{
		hub:         hub,
		userDao:     userDao,
		chatRoomDao: chatRoomDao,
	}
}
