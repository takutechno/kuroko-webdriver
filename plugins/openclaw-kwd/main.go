package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg := defaultBridgeConfig()
	if len(args) == 0 {
		return fmt.Errorf("usage: kwd-openclaw <describe|call>")
	}

	switch args[0] {
	case "describe":
		return writeJSON(os.Stdout, describePlugin(cfg))
	case "call":
		req, err := readCallRequest(os.Stdin)
		if err != nil {
			resp := toolResponse{
				OK:     false,
				Status: statusInvalidRequest,
				Error: &responseError{
					Code:    "invalid_request_json",
					Message: err.Error(),
				},
				Meta: responseMeta{
					Category:      "bridge",
					Mutating:      false,
					TimeoutMS:     0,
					ResponseAtUTC: "",
				},
			}
			_ = writeJSON(os.Stdout, finalizeResponseContextless(cfg, resp))
			return nil
		}
		runner := execKWDRunner{bin: cfg.KWDBin}
		resp := handleCall(context.Background(), cfg, runner, req)
		return writeJSON(os.Stdout, resp)
	case "mcp":
		return serveMCP(os.Stdin, os.Stdout, cfg, execKWDRunner{bin: cfg.KWDBin})
	default:
		return fmt.Errorf("unknown subcommand: %s (expected describe, call, or mcp)", args[0])
	}
}

func readCallRequest(r io.Reader) (callRequest, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return callRequest{}, err
	}
	var req callRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return callRequest{}, err
	}
	if req.Tool == "" {
		return callRequest{}, fmt.Errorf("tool is required")
	}
	return req, nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func finalizeResponseContextless(cfg bridgeConfig, resp toolResponse) toolResponse {
	resp.Meta.DurationMS = 0
	resp.Meta.ResponseAtUTC = ""
	return resp
}
