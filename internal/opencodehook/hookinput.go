package opencodehook

import (
	"encoding/json"
	"fmt"
	"strings"

	"mempro/internal/model"
)

// envelope is the body of every plugin call: the plugin's sequence number
// and the plugin load that numbered it, what the plugin adds from its own
// context, and the hook input or event as opencode gave it.
type envelope struct {
	Seq       int64           `json:"seq"`
	Load      string          `json:"load"`
	Directory string          `json:"directory"`
	Limit     modelLimit      `json:"limit"`
	Version   string          `json:"version"`
	Input     json.RawMessage `json:"input"`
}

// modelLimit is the requesting model's limits from opencode's model
// domain; zero means not reported.
type modelLimit struct {
	Context int `json:"context"`
	Output  int `json:"output"`
}

type promptInput struct {
	SessionID string `json:"sessionID"`
	MessageID string `json:"messageID"`
	Prompt    struct {
		Text string `json:"text"`
	} `json:"prompt"`
}

// contextInput is the session.context hook input as far as the service
// reads it; messages and tools stay raw so they return as received.
type contextInput struct {
	SessionID string                     `json:"sessionID"`
	System    []json.RawMessage          `json:"system"`
	Messages  []json.RawMessage          `json:"messages"`
	Tools     map[string]json.RawMessage `json:"tools"`
}

type toolInput struct {
	Tool      string          `json:"tool"`
	Codemode  bool            `json:"codemode"`
	SessionID string          `json:"sessionID"`
	MessageID string          `json:"messageID"`
	ID        string          `json:"id"`
	Input     json.RawMessage `json:"input"`
	Status    string          `json:"status"`
	Result    struct {
		Content json.RawMessage `json:"content"`
	} `json:"result"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

type eventInput struct {
	Type string `json:"type"`
	Data struct {
		SessionID          string `json:"sessionID"`
		AssistantMessageID string `json:"assistantMessageID"`
		Text               string `json:"text"`
		Tokens             *struct {
			Input  int `json:"input"`
			Output int `json:"output"`
			Cache  struct {
				Read  int `json:"read"`
				Write int `json:"write"`
			} `json:"cache"`
		} `json:"tokens"`
	} `json:"data"`
}

type sessionInput struct {
	SessionID string            `json:"sessionID"`
	Messages  []json.RawMessage `json:"messages"`
}

// message is one request message as far as the service reads it.
type message struct {
	ID    string
	Role  string
	Parts []part
	raw   json.RawMessage
}

type part struct {
	Type string  `json:"type"`
	ID   string  `json:"id"`
	Text *string `json:"text"`
}

func decodeMessages(raws []json.RawMessage) ([]message, error) {
	out := make([]message, len(raws))
	for i, raw := range raws {
		var m struct {
			ID      string            `json:"id"`
			Role    string            `json:"role"`
			Content []json.RawMessage `json:"content"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("message %d: %w", i, err)
		}
		if m.Role == "" {
			return nil, fmt.Errorf("message %d: no role", i)
		}
		parts := make([]part, len(m.Content))
		for j, c := range m.Content {
			if err := json.Unmarshal(c, &parts[j]); err != nil {
				return nil, fmt.Errorf("message %d part %d: %w", i, j, err)
			}
		}
		out[i] = message{ID: m.ID, Role: m.Role, Parts: parts, raw: raw}
	}
	return out, nil
}

func indexOfMessage(msgs []message, id string) int {
	for i, m := range msgs {
		if m.ID != "" && m.ID == id {
			return i
		}
	}
	return -1
}

func lastUserIndex(msgs []message) int {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "user" {
			return i
		}
	}
	return len(msgs)
}

// toolCallIDs lists the ids of msgs' tool-call parts in message order.
func toolCallIDs(msgs []message) []string {
	var ids []string
	for _, m := range msgs {
		for _, p := range m.Parts {
			if p.Type == "tool-call" {
				ids = append(ids, p.ID)
			}
		}
	}
	return ids
}

// assistantText joins the text parts of msgs' assistant messages in
// message order.
func assistantText(msgs []message) string {
	var b strings.Builder
	for _, m := range msgs {
		if m.Role != "assistant" {
			continue
		}
		for _, p := range m.Parts {
			if p.Type == "text" && p.Text != nil {
				b.WriteString(*p.Text)
			}
		}
	}
	return b.String()
}

func firstUserLine(msgs []message) string {
	for _, m := range msgs {
		if m.Role != "user" {
			continue
		}
		for _, p := range m.Parts {
			if p.Type == "text" && p.Text != nil {
				line, _, _ := strings.Cut(strings.TrimSpace(*p.Text), "\n")
				return line
			}
		}
	}
	return ""
}

type textPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// systemPart is the answer's one system part: opencode's own system texts
// unchanged, then the composed working set.
func systemPart(opencode []json.RawMessage, workingSet string) ([]textPart, error) {
	texts := make([]string, 0, len(opencode)+1)
	for i, raw := range opencode {
		var p textPart
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("system part %d: %w", i, err)
		}
		texts = append(texts, p.Text)
	}
	texts = append(texts, workingSet)
	return []textPart{{Type: "text", Text: strings.Join(texts, "\n\n")}}, nil
}

// historyMessages renders the transcript tail as text messages. An empty
// message is left out: the wire shape carries no empty parts.
func historyMessages(tail []model.Message) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(tail))
	for _, m := range tail {
		if m.Content == "" {
			continue
		}
		raw, err := json.Marshal(struct {
			Role    string     `json:"role"`
			Content []textPart `json:"content"`
		}{m.Role, []textPart{{Type: "text", Text: m.Content}}})
		if err != nil {
			return nil, err
		}
		out = append(out, raw)
	}
	return out, nil
}

// turnMessages returns msgs less system-role messages and compaction
// parts, each as received except a tool result whose output was bounded:
// bounded maps its call id to the output the request carries instead.
func turnMessages(msgs []message, bounded map[string]string) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(msgs))
	for _, m := range msgs {
		if m.Role == "system" {
			continue
		}
		if !needsRewrite(m, bounded) {
			out = append(out, m.raw)
			continue
		}
		raw, err := rewriteMessage(m, bounded)
		if err != nil {
			return nil, err
		}
		if raw != nil {
			out = append(out, raw)
		}
	}
	return out, nil
}

func needsRewrite(m message, bounded map[string]string) bool {
	for _, p := range m.Parts {
		if p.Type == "compaction" {
			return true
		}
		if _, ok := bounded[p.ID]; ok && p.Type == "tool-result" {
			return true
		}
	}
	return false
}

// rewriteMessage drops m's compaction parts and replaces bounded tool
// results' output; a message left with no parts is dropped (nil).
func rewriteMessage(m message, bounded map[string]string) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(m.raw, &fields); err != nil {
		return nil, err
	}
	var content []json.RawMessage
	if err := json.Unmarshal(fields["content"], &content); err != nil {
		return nil, err
	}
	kept := make([]json.RawMessage, 0, len(content))
	for i, p := range m.Parts {
		switch out, ok := bounded[p.ID]; {
		case p.Type == "compaction":
			continue
		case p.Type == "tool-result" && ok:
			var pf map[string]json.RawMessage
			if err := json.Unmarshal(content[i], &pf); err != nil {
				return nil, err
			}
			result, err := json.Marshal(struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			}{"text", out})
			if err != nil {
				return nil, err
			}
			pf["result"] = result
			raw, err := json.Marshal(pf)
			if err != nil {
				return nil, err
			}
			kept = append(kept, raw)
		default:
			kept = append(kept, content[i])
		}
	}
	if len(kept) == 0 {
		return nil, nil
	}
	c, err := json.Marshal(kept)
	if err != nil {
		return nil, err
	}
	fields["content"] = c
	return json.Marshal(fields)
}

// toolText is the text a tool result carries to the model: an error's
// message, or the result's content, a string or text items joined by "\n".
func toolText(in toolInput) string {
	if in.Status != "completed" {
		return in.Error.Message
	}
	var s string
	if json.Unmarshal(in.Result.Content, &s) == nil {
		return s
	}
	var items []textPart
	if json.Unmarshal(in.Result.Content, &items) != nil {
		return ""
	}
	texts := make([]string, 0, len(items))
	for _, it := range items {
		if it.Type == "text" {
			texts = append(texts, it.Text)
		}
	}
	return strings.Join(texts, "\n")
}
