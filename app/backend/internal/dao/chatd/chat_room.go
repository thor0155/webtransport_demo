package chatd

import (
	"api/internal/model/entity"
	"fmt"
	"sync"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ChatRoomDao interface {
	// This currently provides a cache after the log-in.
	GetRoom(roomName string) (*entity.ChatRoom, error)
	GetUserList(gorm *gorm.DB, room string) ([]*entity.User, error)
	CreateRoomAndUserList(gorm *gorm.DB, room string, userId string) (*entity.ChatRoom, error)
}

type chatRoomDao struct {
	roomMap                        sync.Map
	chatRoomUserInsertIgnoreClause clause.OnConflict
}

func (c *chatRoomDao) GetRoom(roomName string) (*entity.ChatRoom, error) {
	if o, exists := c.roomMap.Load(roomName); exists {
		return o.(*entity.ChatRoom), nil
	}
	return nil, errors.New("room " + roomName + " not found")
}

func (c *chatRoomDao) CreateRoomAndUserList(gormDb *gorm.DB, roomName string, userId string) (*entity.ChatRoom, error) {
	var room entity.ChatRoom
	if err := gormDb.Where("name=?", roomName).Attrs(entity.ChatRoom{Name: roomName}).FirstOrCreate(&room).Error; err != nil {
		return nil, errors.WithStack(err)
	}
	if err := gormDb.Clauses(c.chatRoomUserInsertIgnoreClause).Create(entity.ChatRoomUsers{
		ChatRoomId: room.Id,
		UserId:     userId,
	}).Error; err != nil {
		return nil, errors.WithStack(err)
	}
	c.roomMap.Store(room.Name, &room)
	return &room, nil
}

func (c *chatRoomDao) GetUserList(gorm *gorm.DB, room string) ([]*entity.User, error) {
	var results []*entity.User
	// A plain read: the member list is only displayed, and FOR UPDATE outside
	// a transaction would just add lock contention with concurrent logins.
	if err := gorm.Table(entity.TableNameChatRoom+" cr").
		Select("u.id, u.name, u.created_at").
		Joins(fmt.Sprintf("JOIN %s cru ON cru.chat_room_id = cr.id", entity.TableNameChatRoomUsers)).
		Joins(fmt.Sprintf("JOIN %s u ON u.id = cru.user_id", entity.TableNameUser)).
		Where("cr.name = ?", room).
		Find(&results).Error; err != nil {
		return nil, errors.WithStack(err)
	}
	return results, nil
}

func NewChatRoomDao() ChatRoomDao {
	return &chatRoomDao{
		chatRoomUserInsertIgnoreClause: clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "chat_room_id"}},
			DoNothing: true,
		},
	}
}
