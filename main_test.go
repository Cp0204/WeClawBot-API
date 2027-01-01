package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendTypingWeixinRejectsExpiredSessionAndUpstreamErrors(t *testing.T) {
	user := &UserConfig{
		BotToken:     "expired-token",
		BotID:        "bot@im.bot",
		IlinkUserID:  "user-1",
		ContextToken: "ctx-1",
	}

	tests := []struct {
		name           string
		getConfigCode  int
		getConfigBody  string
		sendTypingCode int
		sendTypingBody string
		wantErr        bool
	}{
		{
			name:           "getconfig returns errcode with ret 0",
			getConfigCode:  http.StatusOK,
			getConfigBody:  `{"ret":0,"errcode":-14,"errmsg":"session timeout"}`,
			sendTypingCode: http.StatusOK,
			sendTypingBody: `{"ret":0}`,
			wantErr:        true,
		},
		{
			name:           "getconfig returns non-200 status",
			getConfigCode:  http.StatusUnauthorized,
			getConfigBody:  `unauthorized`,
			sendTypingCode: http.StatusOK,
			sendTypingBody: `{"ret":0}`,
			wantErr:        true,
		},
		{
			name:           "getconfig returns empty typing_ticket",
			getConfigCode:  http.StatusOK,
			getConfigBody:  `{"ret":0,"typing_ticket":""}`,
			sendTypingCode: http.StatusOK,
			sendTypingBody: `{"ret":0}`,
			wantErr:        true,
		},
		{
			name:           "sendtyping returns errcode with ret 0",
			getConfigCode:  http.StatusOK,
			getConfigBody:  `{"ret":0,"typing_ticket":"tk-123"}`,
			sendTypingCode: http.StatusOK,
			sendTypingBody: `{"ret":0,"errcode":-14,"errmsg":"session timeout"}`,
			wantErr:        true,
		},
		{
			name:           "sendtyping returns non-200 status",
			getConfigCode:  http.StatusOK,
			getConfigBody:  `{"ret":0,"typing_ticket":"tk-123"}`,
			sendTypingCode: http.StatusInternalServerError,
			sendTypingBody: `internal error`,
			wantErr:        true,
		},
		{
			name:           "valid session succeeds",
			getConfigCode:  http.StatusOK,
			getConfigBody:  `{"ret":0,"typing_ticket":"tk-123"}`,
			sendTypingCode: http.StatusOK,
			sendTypingBody: `{"ret":0}`,
			wantErr:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/ilink/bot/getconfig":
					w.WriteHeader(tc.getConfigCode)
					_, _ = w.Write([]byte(tc.getConfigBody))
				case "/ilink/bot/sendtyping":
					w.WriteHeader(tc.sendTypingCode)
					_, _ = w.Write([]byte(tc.sendTypingBody))
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			origURL := apiBaseURL
			apiBaseURL = srv.URL
			defer func() { apiBaseURL = origURL }()

			err := sendTypingWeixin(user, 1)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
