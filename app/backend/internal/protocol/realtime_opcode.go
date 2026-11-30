package protocol

import "api/internal/frameworks/realtime"

type RequestMessageType = realtime.MessageType

const (
	RequestTypeNone RequestMessageType = iota
	RequestTypePing
	RequestTypeHello
	RequestTypeChat
	RequestTypeChatHistory
)

type ResponseMessageType = realtime.MessageType

const (
	ResponseTypeNone ResponseMessageType = iota
	ResponseTypeLog
	ResponseTypePong
	ResponseTypeLeave
	ResponseTypeWelcome
	ResponseTypeMembers
	ResponseTypeJoin
	ResponseTypeChat
	ResponseTypeRoomInfo
	ResponseTypeChatHistory
)
