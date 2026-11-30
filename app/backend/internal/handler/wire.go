package handler

import (
	"api/internal/frameworks/realtime"
	"api/internal/server/https"

	"github.com/google/wire"
)

var ProvideSet = wire.NewSet(
	ProvideHttpRouters,
	ProvideRealtimeHandlers,
	NewAdminController,
	NewChatController,
	NewLoginController,
)

func ProvideHttpRouters(c1 *adminController) https.RouterRegistries {
	return https.RouterRegistries{c1}
}

func ProvideRealtimeHandlers(c1 *chatController, c2 *loginController) realtime.HandlerRegistrars {
	return realtime.HandlerRegistrars{c1, c2}
}
