package mq

import (
	"api/internal/frameworks/obj"

	"github.com/google/wire"
)

type Objects obj.Objects

var ProvideSet = wire.NewSet(
	NewNatsConfig,
	NewNatsMQ,
	ProvideObjects,
)

func ProvideObjects(n NatsMQ) Objects {
	return Objects{n}
}
