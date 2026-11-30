package server

import (
	"api/internal/frameworks/obj"
	"api/internal/frameworks/realtime"
	"api/internal/server/https"

	"github.com/google/wire"
)

var ProvideSet = wire.NewSet(
	https.ProvideSet,
	realtime.ServerSet,
	ProvideServerObjects,
)

type Objects obj.Objects

// ProvideServerObjects collects the server objects. realtime contributes its
// own objects (server, hub and any dedicated connections) as a whole.
func ProvideServerObjects(s1 *https.HttpServer, rt realtime.Objects) Objects {
	return append(Objects{s1}, rt...)
}
