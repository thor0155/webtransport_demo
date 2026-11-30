package auths

import (
	"api/internal/dao/chatd"
	"api/internal/dao/userd"
	"api/internal/frameworks/db"
	"api/internal/frameworks/realtime"
	"api/internal/model"
	"api/internal/model/entity"
	"api/internal/utils/sessiontool"

	"github.com/cockroachdb/errors"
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
	// cluster-wide check: the user may be connected to another node
	online, err := a.hub.IsOnline(ctx, hello.Id)
	if err != nil {
		return nil, err
	}
	if online {
		return nil, errors.Newf("User %q has logged in.", hello.Id)
	}

	user := &entity.User{}
	if err = ctx.GetGorm().Transaction(func(tx *gorm.DB) error {

		user, err = a.userDao.MustGetUser(ctx.GetGorm(), hello.Id, hello.Name)
		if err != nil {
			return err
		}

		if _, err := a.chatRoomDao.CreateRoomAndUserList(ctx.GetGorm(), hello.Room, user.Id); err != nil {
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

func NewAuthService(hub realtime.Hub, userDao userd.UserDao, chatRoomDao chatd.ChatRoomDao) AuthService {
	return &authService{
		hub:         hub,
		userDao:     userDao,
		chatRoomDao: chatRoomDao,
	}
}
