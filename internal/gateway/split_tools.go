package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"naparnikadmin/internal/naparnik"
)

// Keep the IDs and names of splittable argument fields. The existing checkpoint
// fingerprint verifies the reconstructed calls without storing their arguments.
func splitFieldsJSON(calls []naparnik.ToolCall) string {
	fields := make(map[string]string, len(calls))
	splittable := false
	for _, call := range calls {
		if call.ID == "" {
			return ""
		}
		if _, exists := fields[call.ID]; exists {
			return ""
		}
		fields[call.ID] = ""
		var args map[string]json.RawMessage
		if json.Unmarshal([]byte(call.Function.Arguments), &args) != nil {
			continue
		}
		var field string
		for name, value := range args {
			var items []json.RawMessage
			if json.Unmarshal(value, &items) == nil && len(items) > 1 {
				if field != "" || name == "" {
					field = ""
					break
				}
				field = name
			}
		}
		fields[call.ID] = field
		splittable = splittable || field != ""
	}
	if !splittable {
		return ""
	}
	encoded, _ := json.Marshal(fields)
	return string(encoded)
}

func (e *Engine) restoreSplitCalls(ctx context.Context, in Input, sessionKey string) ([]Turn, error) {
	fingerprint, index := anchorOf(in.Turns)
	if index < 0 || len(in.Turns[index].Calls) == 0 || index+1 == len(in.Turns) || in.Turns[index+1].Role != RoleTool {
		return in.Turns, nil
	}
	checkpoints, err := e.store.SplitCheckpoints(ctx, in.Token.ID, in.Protocol, sessionKey)
	if err != nil {
		return nil, err
	}
	for _, cp := range checkpoints {
		if cp.Fingerprint == fingerprint {
			return in.Turns, nil
		}
	}

	end := index + 1
	var results []naparnik.ToolResult
	for end < len(in.Turns) && in.Turns[end].Role == RoleTool {
		results = append(results, in.Turns[end].Results...)
		end++
	}
	assistant := in.Turns[index]
	trailingTools := slices.ContainsFunc(in.Turns[end:], func(turn Turn) bool { return turn.Role == RoleTool })
	recognized := false
	for _, cp := range checkpoints {
		var fields map[string]string
		if json.Unmarshal([]byte(cp.SplitFieldsJSON), &fields) != nil {
			continue
		}
		calls, joined, split := joinSplitCalls(assistant.Calls, results, fields)
		recognized = recognized || split
		if calls == nil || trailingTools || answerDigest(assistant.Text, calls) != cp.Fingerprint {
			continue
		}
		turns := slices.Clone(in.Turns[:index+1])
		turns[index].Calls = calls
		turns = append(turns, Turn{Role: RoleTool, Results: joined})
		return append(turns, in.Turns[end:]...), nil
	}
	if recognized {
		return nil, NewError(http.StatusBadRequest, "invalid_tool_results",
			"Части вызова инструмента и их результаты должны соответствовать исходному вызову Напарника.")
	}
	return in.Turns, nil
}

// The original ID starts each group. Its children must follow it in the calls
// list, but the client can send the results in any order.
func joinSplitCalls(calls []naparnik.ToolCall, results []naparnik.ToolResult, fields map[string]string) ([]naparnik.ToolCall, []naparnik.ToolResult, bool) {
	split := false
	for _, call := range calls {
		if _, _, ok := splitArgument(call, fields[call.ID]); ok {
			split = true
			break
		}
	}
	if !split || len(calls) <= len(fields) || len(results) != len(calls) {
		return nil, nil, split
	}
	byID := make(map[string]naparnik.ToolResult, len(results))
	for _, result := range results {
		byID[result.ToolCallID] = result
	}
	originals := make([]naparnik.ToolCall, 0, len(fields))
	joined := make([]naparnik.ToolResult, 0, len(fields))
	for start := 0; start < len(calls); {
		parent := calls[start]
		field, known := fields[parent.ID]
		if !known {
			return nil, nil, true
		}
		end := start + 1
		for end < len(calls) {
			if _, nextParent := fields[calls[end].ID]; nextParent {
				break
			}
			end++
		}
		original, result, ok := joinToolGroup(calls[start:end], field, byID)
		if !ok {
			return nil, nil, true
		}
		originals = append(originals, original)
		joined = append(joined, result)
		start = end
	}
	if len(originals) != len(fields) || len(byID) != 0 {
		return nil, nil, true
	}
	return originals, joined, true
}

type splitToolOutput struct {
	Status  string `json:"status"`
	Content any    `json:"content"`
	Details any    `json:"details,omitempty"`
}

func joinToolGroup(calls []naparnik.ToolCall, field string, byID map[string]naparnik.ToolResult) (naparnik.ToolCall, naparnik.ToolResult, bool) {
	parent := calls[0]
	if len(calls) == 1 {
		result, ok := byID[parent.ID]
		delete(byID, parent.ID)
		return parent, result, ok
	}
	status := "ok"
	var common string
	items := make([]json.RawMessage, 0, len(calls))
	outputs := make([]splitToolOutput, 0, len(calls))
	for _, call := range calls {
		args, item, valid := splitArgument(call, field)
		result, found := byID[call.ID]
		if !valid || !found || call.Function.Name != parent.Function.Name {
			return parent, naparnik.ToolResult{}, false
		}
		delete(byID, call.ID)
		delete(args, field)
		shared, _ := json.Marshal(args)
		if len(items) == 0 {
			common = normalizeArgs(string(shared))
		} else if common != normalizeArgs(string(shared)) {
			return parent, naparnik.ToolResult{}, false
		}
		if result.Status != "ok" {
			status = "error"
		}
		items = append(items, item)
		outputs = append(outputs, splitToolOutput{Status: result.Status, Content: result.Content, Details: result.Details})
	}
	var args map[string]json.RawMessage
	_ = json.Unmarshal([]byte(common), &args)
	args[field], _ = json.Marshal(items)
	arguments, _ := json.Marshal(args)
	parent.Function.Arguments = string(arguments)
	content, err := json.Marshal(outputs)
	return parent, naparnik.ToolResult{ToolCallID: parent.ID, Status: status, Content: string(content)}, err == nil
}

func splitArgument(call naparnik.ToolCall, field string) (map[string]json.RawMessage, json.RawMessage, bool) {
	var args map[string]json.RawMessage
	var items []json.RawMessage
	if field == "" || json.Unmarshal([]byte(call.Function.Arguments), &args) != nil ||
		json.Unmarshal(args[field], &items) != nil || len(items) != 1 {
		return nil, nil, false
	}
	return args, items[0], true
}
