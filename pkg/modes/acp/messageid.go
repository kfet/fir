package acp

import acpsdk "github.com/coder/acp-go-sdk"

// withMessageID stamps the current assistant messageId on a message or
// thought chunk. Chunks outside an assistant message are left unstamped.
func (s *firSession) withMessageID(u acpsdk.SessionUpdate) acpsdk.SessionUpdate {
	id, _ := s.messageID.Load().(string)
	if id == "" {
		return u
	}
	mid := acpsdk.MessageId(id)
	switch {
	case u.AgentMessageChunk != nil:
		u.AgentMessageChunk.MessageId = &mid
	case u.AgentThoughtChunk != nil:
		u.AgentThoughtChunk.MessageId = &mid
	}
	return u
}
