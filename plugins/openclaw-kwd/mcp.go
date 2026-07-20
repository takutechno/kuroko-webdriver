package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

const mcpProtocolVersion = "2024-11-05"

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func serveMCP(in io.Reader, out io.Writer, cfg bridgeConfig, runner kwdRunner) error {
	decoder := json.NewDecoder(in)
	encoder := json.NewEncoder(out)
	for {
		var req mcpRequest
		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if len(req.ID) == 0 {
			continue
		}
		if err := encoder.Encode(handleMCPRequest(req, cfg, runner)); err != nil {
			return err
		}
	}
}

func handleMCPRequest(req mcpRequest, cfg bridgeConfig, runner kwdRunner) mcpResponse {
	response := mcpResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		response.Result = map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "kuroko-webdriver", "version": "0.1.0"},
		}
	case "tools/list":
		tools := make([]map[string]any, 0)
		for _, def := range toolCatalog() {
			if toolAllowed(cfg, def) {
				tools = append(tools, map[string]any{"name": def.Name, "description": def.Description, "inputSchema": def.InputSchema})
			}
		}
		response.Result = map[string]any{"tools": tools}
	case "tools/call":
		var params mcpToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			response.Error = &mcpError{Code: -32602, Message: "tools/call requires name and object arguments"}
			return response
		}
		if len(params.Arguments) == 0 {
			params.Arguments = json.RawMessage(`{}`)
		}
		bridgeResp := handleCall(context.Background(), cfg, runner, callRequest{RequestID: string(req.ID), Tool: params.Name, Input: params.Arguments})
		payload, err := json.Marshal(bridgeResp)
		if err != nil {
			response.Error = &mcpError{Code: -32603, Message: fmt.Sprintf("encode tool response: %v", err)}
			return response
		}
		response.Result = map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(payload)}},
			"isError": !bridgeResp.OK,
		}
	default:
		response.Error = &mcpError{Code: -32601, Message: "method not found"}
	}
	return response
}
