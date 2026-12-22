package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func registerIntegrations(api *http.ServeMux, s *store, ext string) {
	api.HandleFunc("GET "+ext+"/integrations", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		typeFilter := r.URL.Query().Get("type")
		var out []obj
		for _, integ := range s.integrations {
			if typeFilter != "" && integ["type"] != typeFilter {
				continue
			}
			out = append(out, integ)
		}
		if out == nil {
			out = []obj{}
		}
		writeJSON(w, 200, obj{"data": out})
	})

	api.HandleFunc("GET "+ext+"/integrations/webhooks", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		out := make([]obj, len(s.webhooks))
		copy(out, s.webhooks)
		writeJSON(w, 200, obj{"data": out})
	})

	api.HandleFunc("GET "+ext+"/integrations/webhooks/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		id := r.PathValue("id")
		for _, wh := range s.webhooks {
			if wh["id"] == id {
				writeJSON(w, 200, wh)
				return
			}
		}
		writeJSON(w, 404, obj{"message": "Webhook not found"})
	})

	api.HandleFunc("GET "+ext+"/integrations/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		id := r.PathValue("id")
		for _, integ := range s.integrations {
			if integ["id"] == id {
				writeJSON(w, 200, integ)
				return
			}
		}
		writeJSON(w, 404, obj{"message": "Integration not found"})
	})

	// Mock-only: add a console-managed webhook to test that the data source reads it.
	api.HandleFunc("POST "+ext+"/_mock/webhooks", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, obj{"message": "invalid body"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.webhooks = append(s.webhooks, in)
		writeJSON(w, 201, in)
	})
}

// buildIntegration normalises the nullable timestamp fields: the API returns them as strings or JSON null.
// The mock stores them as strings (empty = never set) and converts on the way out.
func buildIntegration(id, intType, name, status string, lastTestedAt, lastErrorMessage, lastErrorAt, lastEditedAt string) obj {
	nullOrStr := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	return obj{
		"id":               id,
		"type":             intType,
		"name":             name,
		"displayName":      displayNameFor(intType),
		"status":           status,
		"connected":        status == "ACTIVE",
		"lastTestedAt":     nullOrStr(lastTestedAt),
		"lastErrorMessage": nullOrStr(lastErrorMessage),
		"lastErrorAt":      nullOrStr(lastErrorAt),
		"lastEditedAt":     nullOrStr(lastEditedAt),
	}
}

func displayNameFor(intType string) string {
	switch strings.ToUpper(intType) {
	case "SLACK":
		return "Slack"
	case "TEAMS":
		return "Microsoft Teams"
	case "JIRA":
		return "Jira"
	case "GITHUB":
		return "GitHub"
	case "GITLAB":
		return "GitLab"
	case "BITBUCKET":
		return "Bitbucket"
	case "WEBHOOK":
		return "Webhook"
	}
	return intType
}

func buildWebhook(id, integrationID, name, payloadURL, authMethod, authUsername, authHeaderName string, additionalHeaders []string, shareAuditLogs bool) obj {
	auth := obj{"method": authMethod}
	if authUsername != "" {
		auth["username"] = authUsername
	}
	if authHeaderName != "" {
		auth["headerName"] = authHeaderName
	}
	headers := make([]obj, len(additionalHeaders))
	for i, h := range additionalHeaders {
		headers[i] = obj{"name": h}
	}
	return obj{
		"id":                id,
		"integrationId":     integrationID,
		"name":              name,
		"payloadUrl":        payloadURL,
		"authentication":    auth,
		"additionalHeaders": headers,
		"shareAuditLogs":    shareAuditLogs,
	}
}
