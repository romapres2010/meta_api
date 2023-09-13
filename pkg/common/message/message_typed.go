package message

const MES_MESSAGE_NOT_FOUND = "MESSAGE_NOT_FOUND"

// Типизированные сообщения
var globalTypedMessages = map[string]Message{
    MES_MESSAGE_NOT_FOUND: {0, 0, MESSAGE_ERROR, MES_MESSAGE_NOT_FOUND, "Message with code '%s' was not found: [args='%s']", nil, nil, nil},
}
