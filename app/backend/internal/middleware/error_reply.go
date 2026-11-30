package middleware

import (
	"api/internal/frameworks/errorx"
	"api/internal/frameworks/realtime"
	"api/internal/model"
	"api/internal/protocol"
	"api/internal/utils/codectool"
)

// RealtimeErrorReply reports handler errors to the client as log messages.
func RealtimeErrorReply(ctx realtime.Context) error {

	ctx.Next()
	for _, err := range ctx.Errors() {

		code := errorx.GetCode(err)
		if b, err := codectool.EncodeLogPayload(model.LogLevelError, code, err.Error()); err != nil {
			return err
		} else {
			if err := ctx.ReplySync(protocol.ResponseTypeLog, b); err != nil {
				return err
			}
		}
	}
	return nil
}
