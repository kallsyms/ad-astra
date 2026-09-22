package demonware

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
)

type AuthRequest struct {
	UserID       uint64
	Username     string
	Token        string
	AuthTask     uint64
	IVSeed       uint64
	TitleID      string
	SessionKey   [24]byte
	DecodedToken []byte
}

type demonwareAuthEnvelope struct {
	ExtraData json.RawMessage `json:"extra_data"`
	AuthTask  json.RawMessage `json:"auth_task"`
	IVSeed    json.RawMessage `json:"iv_seed"`
	TitleID   json.RawMessage `json:"title_id"`
}

type demonwareAuthExtraData struct {
	Token   string          `json:"token"`
	Version json.RawMessage `json:"version"`
}

func ParseAuthRequest(body []byte) AuthRequest {
	req := AuthRequest{
		AuthTask: 18,
		IVSeed:   1,
		TitleID:  "5378",
	}
	if len(body) == 0 {
		return req
	}

	var env demonwareAuthEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		slog.Warn("failed to decode demonware auth envelope", "err", err)
		return req
	}

	if v, ok := parseJSONUint(env.AuthTask); ok {
		req.AuthTask = v
	}
	if v, ok := parseJSONUint(env.IVSeed); ok {
		req.IVSeed = v
	}
	if v, ok := parseJSONString(env.TitleID); ok {
		req.TitleID = v
	}

	var extra demonwareAuthExtraData
	if len(env.ExtraData) > 0 {
		if extraJSON, ok := parseJSONString(env.ExtraData); ok {
			if err := json.Unmarshal([]byte(extraJSON), &extra); err != nil {
				slog.Warn("failed to decode demonware auth extra_data", "err", err)
			}
		} else if err := json.Unmarshal(env.ExtraData, &extra); err != nil {
			slog.Warn("failed to decode demonware auth extra_data", "err", err)
		}
	}
	req.Token = extra.Token
	if token, err := base64.StdEncoding.DecodeString(req.Token); err == nil {
		req.DecodedToken = token
	}

	slog.Info("decoded demonware auth request",
		"auth_task", req.AuthTask,
		"iv_seed", req.IVSeed,
		"title_id", req.TitleID,
		"token_len", len(req.Token),
		"decoded_token_len", len(req.DecodedToken),
	)
	return req
}

func parseJSONUint(raw json.RawMessage) (uint64, bool) {
	text, ok := parseJSONString(raw)
	if !ok {
		text = strings.TrimSpace(string(raw))
	}
	if text == "" {
		return 0, false
	}
	value, err := strconv.ParseUint(text, 10, 64)
	return value, err == nil
}

func parseJSONString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, true
	}
	return "", false
}
