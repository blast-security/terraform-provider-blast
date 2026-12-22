// Command mockserver is an in-memory fake of the Blast External API (the subset the
// provider uses) plus the OAuth token endpoint. Use it to try the provider locally:
//
//	go run ./tools/mockserver -addr :8089
//	export BLAST_API_URL=http://localhost:8089 BLAST_TOKEN_URL=http://localhost:8089/auth/v1/token
//	export BLAST_CLIENT_ID=test BLAST_CLIENT_SECRET=test
//
// It deliberately returns some enum values as raw keys (e.g. ACCOUNT_ID) to exercise
// the provider's label/raw-key normalisation.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type obj = map[string]any

type store struct {
	mu           sync.Mutex
	seq          int
	exclusions   map[string]obj
	tasks        map[string]obj
	automations  map[string]obj
	gaps         map[string]obj
	guardrails   []obj
	controls     []obj
	policies     map[string]string
	projects     map[string]obj
	orgUnits     []obj
	integrations []obj
	webhooks     []obj
}

func newStore() *store {
	return &store{
		exclusions:  map[string]obj{},
		automations: map[string]obj{},
		tasks:       map[string]obj{},
		gaps: map[string]obj{
			"gap-seed-1": {
				"id": "gap-seed-1", "projectId": "",
				"name": "Unused exclusion", "category": "exclusion_hygiene",
				"type": "UNUSED_EXCLUSION", "priorityScore": 42.0,
				"priorityLevel": "medium", "isQuickWin": true,
				"status": "open", "gainPoints": 10.0,
				"createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z",
				"priorityIndicators": obj{
					"effectiveExposure":    obj{"count": 0, "weight": 0.0, "maxWeight": 0.0},
					"suspiciousActivities": obj{"count": 0, "weight": 0.0, "maxWeight": 0.0},
					"violationsFound":      obj{"count": 0, "weight": 0.0, "maxWeight": 0.0},
					"threatIntel":          obj{"count": 0, "weight": 0.0, "maxWeight": 0.0, "threatId": "", "link": ""},
				},
				"mitigation": obj{
					"description": "Remove unused exclusion", "link": "", "guardrailName": "", "guardrailId": "", "impactLabel": "",
				},
			},
		},
		guardrails: []obj{
			{"id": "gr-1", "catalogId": "g-aws-s3-73735b0c", "name": "Block public S3 buckets", "severity": "High", "status": "Active",
				"coverage": 80.0, "platformType": "Amazon Web Services", "platformService": "S3", "risks": []string{"Data Leakage"},
				"guardrailType": "Configuration Restriction", "securityFrameworks": []string{"CIS AWS Foundations 4.0"},
				"description": "Prevents S3 buckets from being made public.", "policyId": "pol-1",
				"securityControls": []obj{{"id": "sc-1", "name": "blast-scp-baseline", "type": "Service Control Policy", "status": "Active"}}},
			{"id": "gr-2", "catalogId": "g-aws-vpc-f7264580", "name": "Deny default VPC usage", "severity": "Medium", "status": "Active",
				"coverage": 40.0, "platformType": "Amazon Web Services", "platformService": "VPC", "risks": []string{"Network Exposure"}},
			{"id": "gr-3", "catalogId": "g-az-st-11111111", "name": "Azure storage TLS", "severity": "High", "status": "Inactive",
				"platformType": "Azure Cloud", "platformService": "Storage"},
		},
		controls: []obj{
			{"id": "sc-1", "name": "blast-scp-baseline", "type": "Service Control Policy", "cloudProvider": "Amazon Web Services",
				"status": "Active", "attachedGuardrails": []string{"g-aws-s3-73735b0c"}, "controlId": "arn:aws:organizations::111111111111:policy/o-abc/service_control_policy/p-abc",
				"platformResources": []obj{{"resourceId": "ou-abcd-11111111", "resourceName": "Prod", "resourceType": "OU", "platformType": "Amazon Web Services", "attachedEffectiveness": true, "monitored": true}}},
			{"id": "sc-2", "name": "blast-rcp-data", "type": "Resource Control Policy", "cloudProvider": "Amazon Web Services", "status": "Active"},
		},
		projects: map[string]obj{
			"prj-default": {"id": "prj-default", "name": "All Cloud Units", "default": true, "status": "ACTIVE",
				"types": []string{"PROJECT_TYPE_DEFAULT"}, "description": ""},
		},
		orgUnits: []obj{
			{"id": "r-abcd", "name": "Root", "type": "ROOT", "platformType": "Amazon Web Services", "platformOrgId": "o-abc", "monitoringStatus": "MONITORED"},
			{"id": "ou-abcd-11111111", "name": "Prod", "type": "ORGANIZATIONAL_UNIT", "platformType": "Amazon Web Services", "platformOrgId": "o-abc", "parentId": "r-abcd", "monitoringStatus": "MONITORED"},
			{"id": "ou-abcd-22222222", "name": "Dev", "type": "ORGANIZATIONAL_UNIT", "platformType": "Amazon Web Services", "platformOrgId": "o-abc", "parentId": "r-abcd", "monitoringStatus": "MONITORED"},
			{"id": "111111111111", "name": "prod-payments", "type": "ACCOUNT", "platformType": "Amazon Web Services", "platformOrgId": "o-abc", "parentId": "ou-abcd-11111111", "monitoringStatus": "MONITORED"},
			{"id": "222222222222", "name": "dev-sandbox", "type": "ACCOUNT", "platformType": "Amazon Web Services", "platformOrgId": "o-abc", "parentId": "ou-abcd-22222222", "monitoringStatus": "MONITORED"},
		},
		policies: map[string]string{
			"sc-1": `{"Version":"2012-10-17","Statement":[{"Sid":"DenyPublicS3","Effect":"Deny","Action":"s3:PutBucketPolicy","Resource":"*"}]}`,
			"sc-2": `{"Version":"2012-10-17","Statement":[]}`,
		},
		integrations: []obj{
			buildIntegration("intg-slack-1", "SLACK", "slack", "ACTIVE", "2026-01-01T00:00:00Z", "", "", "2026-01-01T00:00:00Z"),
			buildIntegration("intg-webhook-1", "WEBHOOK", "webhooks", "ACTIVE", "2026-01-01T00:00:00Z", "", "", "2026-01-01T00:00:00Z"),
		},
		webhooks: []obj{
			buildWebhook("wh-seed-1", "intg-webhook-1", "SIEM", "https://siem.example.com/blast", "BEARER_TOKEN", "", "", []string{"X-Source"}, true),
		},
	}
}

func (s *store) id(prefix string) string { s.seq++; return fmt.Sprintf("%s-%04d", prefix, s.seq) }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func page(data []obj) obj {
	if data == nil {
		data = []obj{}
	}
	// Stable order, like the real (sorted, paginated) API. Go map iteration is random, and a
	// random order makes list data sources drift between plans.
	sort.SliceStable(data, func(i, j int) bool { return fmt.Sprint(data[i]["id"]) < fmt.Sprint(data[j]["id"]) })
	return obj{"data": data, "page": obj{"size": len(data), "number": 0, "totalElements": len(data), "totalPages": 1}}
}

// rawKey turns "Account ID" into "ACCOUNT_ID" the way the backend's raw enum keys look.
func rawKey(s string) string { return strings.ToUpper(strings.ReplaceAll(s, " ", "_")) }

func main() {
	addr := flag.String("addr", ":8089", "listen address")
	flag.Parse()
	s := newStore()
	const token = "mock-token"

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/v1/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("client_id") == "" || r.Form.Get("client_secret") == "" {
			writeJSON(w, 401, obj{"error": "invalid_client"})
			return
		}
		writeJSON(w, 200, obj{"access_token": token, "token_type": "Bearer", "expires_in": 3600})
	})

	api := http.NewServeMux()
	ext := "/api/v1/external"

	// ---- exclusions ----
	api.HandleFunc("GET "+ext+"/exclusions", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		gid := r.URL.Query().Get("guardrailId")
		var out []obj
		for _, e := range s.exclusions {
			if gid != "" && !strings.Contains(fmt.Sprint(e["guardrailCatalogIds"]), gid) {
				continue
			}
			out = append(out, e)
		}
		writeJSON(w, 200, page(out))
	})
	api.HandleFunc("POST "+ext+"/exclusions", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in["name"] == nil {
			writeJSON(w, 400, obj{"message": "name is required"})
			return
		}
		if (in["sources"] != nil) == (in["targets"] != nil) {
			writeJSON(w, 400, obj{"message": "provide either sources or targets"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		now := time.Now().UTC().Format(time.RFC3339)
		e := obj{"id": s.id("exc"), "name": in["name"], "note": in["note"], "guardrailCatalogIds": in["guardrailCatalogIds"],
			"platformType": "AWS", "sources": rawRules(in["sources"]), "targets": rawRules(in["targets"]),
			"createdAt": now, "updatedAt": now, "createdBy": "terraform@blast.security", "isExpired": false}
		if in["expirationDate"] != nil {
			e["expirationDate"] = fmt.Sprint(in["expirationDate"]) + "T00:00:00.000Z"
		}
		s.exclusions[e["id"].(string)] = e
		writeJSON(w, 201, e)
	})
	api.HandleFunc("GET "+ext+"/exclusions/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if e, ok := s.exclusions[r.PathValue("id")]; ok {
			writeJSON(w, 200, e)
			return
		}
		writeJSON(w, 404, obj{"message": "Exclusion not found"})
	})
	api.HandleFunc("PATCH "+ext+"/exclusions/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.mu.Lock()
		defer s.mu.Unlock()
		e, ok := s.exclusions[r.PathValue("id")]
		if !ok {
			writeJSON(w, 404, obj{"message": "Exclusion not found"})
			return
		}
		for _, k := range []string{"name", "note"} {
			if v, ok := in[k]; ok {
				e[k] = v
			}
		}
		for _, k := range []string{"sources", "targets"} {
			if v, ok := in[k]; ok && v != nil {
				e[k] = rawRules(v)
			}
		}
		e["updatedAt"] = time.Now().UTC().Format(time.RFC3339)
		writeJSON(w, 200, e)
	})
	api.HandleFunc("DELETE "+ext+"/exclusions/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		id := r.PathValue("id")
		if _, ok := s.exclusions[id]; !ok {
			writeJSON(w, 404, obj{"message": "Exclusion not found"})
			return
		}
		delete(s.exclusions, id)
		writeJSON(w, 200, obj{"id": id, "deleted": true})
	})

	// ---- guardrails ----
	api.HandleFunc("GET "+ext+"/guardrails", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var out []obj
		for _, g := range s.guardrails {
			if v := q.Get("platformType"); v != "" && !strings.Contains(v, fmt.Sprint(g["platformType"])) {
				continue
			}
			if v := q.Get("severity"); v != "" && !strings.Contains(v, fmt.Sprint(g["severity"])) {
				continue
			}
			if v := q.Get("status"); v != "" && v != g["status"] {
				continue
			}
			if v := q.Get("name"); v != "" && !strings.Contains(strings.ToLower(fmt.Sprint(g["name"])), strings.ToLower(v)) {
				continue
			}
			out = append(out, g)
		}
		writeJSON(w, 200, page(out))
	})
	api.HandleFunc("GET "+ext+"/guardrails/{catalogId}", func(w http.ResponseWriter, r *http.Request) {
		for _, g := range s.guardrails {
			if g["catalogId"] == r.PathValue("catalogId") {
				writeJSON(w, 200, g)
				return
			}
		}
		writeJSON(w, 404, obj{"message": "Guardrail not found"})
	})

	// ---- security controls ----
	api.HandleFunc("GET "+ext+"/security-controls", func(w http.ResponseWriter, r *http.Request) {
		t := r.URL.Query().Get("securityControlType")
		var out []obj
		for _, c := range s.controls {
			if t != "" && t != c["type"] {
				continue
			}
			out = append(out, c)
		}
		writeJSON(w, 200, page(out))
	})
	api.HandleFunc("GET "+ext+"/security-controls/{id}", func(w http.ResponseWriter, r *http.Request) {
		for _, c := range s.controls {
			if c["id"] == r.PathValue("id") {
				writeJSON(w, 200, c)
				return
			}
		}
		writeJSON(w, 404, obj{"message": "Security control not found"})
	})
	api.HandleFunc("GET "+ext+"/security-controls/{id}/policy", func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.policies[r.PathValue("id")]
		if !ok {
			writeJSON(w, 404, obj{"message": "Policy not found"})
			return
		}
		writeJSON(w, 200, obj{"content": p})
	})

	// ---- tasks ----
	newTask := func(in obj, typ string) obj {
		t := obj{"id": s.id("task"), "status": "Open", "type": typ, "createdAt": time.Now().UTC().Format(time.RFC3339)}
		for k, v := range in {
			t[k] = v
		}
		if t["name"] == nil || t["name"] == "" {
			t["name"] = "Control change " + t["id"].(string)
		}
		s.tasks[t["id"].(string)] = t
		return t
	}
	api.HandleFunc("POST "+ext+"/tasks", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		for _, k := range []string{"name", "guardrailCatalogIds", "securityControlType", "platformUnitIds", "securityControlName"} {
			if in[k] == nil {
				writeJSON(w, 400, obj{"message": k + " is required"})
				return
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(in, "newControl")
		if in["platformType"] == nil {
			in["platformType"] = "Amazon Web Services"
		}
		writeJSON(w, 201, newTask(in, "Guardrail"))
	})
	api.HandleFunc("POST "+ext+"/tasks/control-changes", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["securityControlId"] == nil || in["policy"] == nil {
			writeJSON(w, 400, obj{"message": "securityControlId and policy are required"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, t := range s.tasks {
			if t["type"] == "Control" && t["securityControlId"] == in["securityControlId"] && t["status"] == "Open" {
				writeJSON(w, 409, obj{"message": "An open control-change task already exists"})
				return
			}
		}
		writeJSON(w, 201, newTask(in, "Control"))
	})
	api.HandleFunc("GET "+ext+"/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if t, ok := s.tasks[r.PathValue("id")]; ok {
			writeJSON(w, 200, t)
			return
		}
		writeJSON(w, 404, obj{"message": "Task not found"})
	})
	api.HandleFunc("PATCH "+ext+"/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.mu.Lock()
		defer s.mu.Unlock()
		t, ok := s.tasks[r.PathValue("id")]
		if !ok {
			writeJSON(w, 404, obj{"message": "Task not found"})
			return
		}
		for _, k := range []string{"name", "status"} {
			if v, ok := in[k]; ok && v != "" {
				t[k] = v
			}
		}
		writeJSON(w, 200, t)
	})
	api.HandleFunc("DELETE "+ext+"/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		id := r.PathValue("id")
		if _, ok := s.tasks[id]; !ok {
			writeJSON(w, 404, obj{"message": "Task not found"})
			return
		}
		delete(s.tasks, id)
		writeJSON(w, 200, obj{"id": id, "deleted": true})
	})
	api.HandleFunc("POST "+ext+"/tasks/{id}/terraform-pr", func(w http.ResponseWriter, r *http.Request) {
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.mu.Lock()
		defer s.mu.Unlock()
		t, ok := s.tasks[r.PathValue("id")]
		if !ok {
			writeJSON(w, 404, obj{"message": "Task not found"})
			return
		}
		u := "https://github.com/acme/infra/pull/" + strings.TrimPrefix(t["id"].(string), "task-")
		t["terraformPrUrl"] = u
		writeJSON(w, 201, obj{"id": t["id"], "url": u, "title": in["title"]})
	})

	// ---- projects (tenant-scoped: reject x-project-id to prove the provider omits it) ----
	unitByID := func(id string) obj {
		for _, u := range s.orgUnits {
			if u["id"] == id {
				return obj{"id": id, "name": u["name"], "platformType": u["platformType"], "platformOrgId": u["platformOrgId"],
					"groupingUnit": u["type"] != "ACCOUNT", "unitTypes": []string{fmt.Sprint(u["type"])}, "regions": []string{}}
			}
		}
		return nil
	}
	setUnits := func(p obj, ids []any) bool {
		units := []obj{}
		plats := map[string]bool{}
		for _, id := range ids {
			u := unitByID(fmt.Sprint(id))
			if u == nil {
				return false
			}
			units = append(units, u)
			plats[fmt.Sprint(u["platformType"])] = true
		}
		pl := []string{}
		for k := range plats {
			pl = append(pl, k)
		}
		p["units"], p["numberOfUnits"], p["platformTypes"] = units, len(units), pl
		return true
	}
	rawTypes := func(v any) []string { // "Production,Test" -> ["PROJECT_TYPE_PRODUCTION", ...]
		out := []string{}
		for _, t := range strings.Split(fmt.Sprint(v), ",") {
			if t = strings.TrimSpace(t); t != "" {
				out = append(out, "PROJECT_TYPE_"+rawKey(t))
			}
		}
		return out
	}
	lean := func(p obj) obj {
		return obj{"id": p["id"], "name": p["name"], "status": p["status"], "default": p["default"],
			"platformTypes": p["platformTypes"], "numberOfUnits": p["numberOfUnits"]}
	}
	nameTaken := func(name, except string) bool {
		for id, p := range s.projects {
			if id != except && strings.EqualFold(fmt.Sprint(p["name"]), name) {
				return true
			}
		}
		return false
	}
	projectGuard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-project-id") != "" {
				writeJSON(w, 400, obj{"message": "projects endpoints are tenant-scoped; x-project-id must not be sent"})
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			h(w, r)
		}
	}
	api.HandleFunc("GET "+ext+"/projects", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var out []obj
		for _, p := range s.projects {
			if v := q.Get("search"); v != "" && !strings.Contains(strings.ToLower(fmt.Sprint(p["name"])), strings.ToLower(v)) {
				continue
			}
			out = append(out, lean(p))
		}
		writeJSON(w, 200, page(out))
	}))
	api.HandleFunc("GET "+ext+"/projects/name-available", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		n := r.URL.Query().Get("name")
		writeJSON(w, 200, obj{"name": n, "available": !nameTaken(n, "")})
	}))
	api.HandleFunc("GET "+ext+"/projects/organizations", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		pid := r.URL.Query().Get("projectId")
		if pid == "" {
			writeJSON(w, 200, obj{"data": s.orgUnits})
			return
		}
		p, ok := s.projects[pid]
		if !ok {
			writeJSON(w, 404, obj{"message": "Project not found"})
			return
		}
		var out []obj
		units, _ := p["units"].([]obj)
		for _, u := range units {
			for _, o := range s.orgUnits {
				if o["id"] == u["id"] {
					out = append(out, o)
				}
			}
		}
		writeJSON(w, 200, obj{"data": out})
	}))
	api.HandleFunc("POST "+ext+"/projects", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		name := fmt.Sprint(in["name"])
		if in["name"] == nil || name == "" || strings.EqualFold(name, "All Cloud Units") || nameTaken(name, "") {
			writeJSON(w, 400, obj{"message": "Reserved or duplicate name"})
			return
		}
		p := obj{"id": s.id("prj"), "name": name, "description": in["description"], "status": "ACTIVE", "default": false,
			"types": rawTypes(in["types"])}
		if in["types"] == nil {
			p["types"] = []string{}
		}
		ids, _ := in["unitIds"].([]any)
		if !setUnits(p, ids) {
			writeJSON(w, 400, obj{"message": "unknown unit id"})
			return
		}
		s.projects[p["id"].(string)] = p
		writeJSON(w, 201, p)
	}))
	api.HandleFunc("GET "+ext+"/projects/{id}", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := s.projects[r.PathValue("id")]; ok {
			writeJSON(w, 200, p)
			return
		}
		writeJSON(w, 404, obj{"message": "Project not found"})
	}))
	api.HandleFunc("PUT "+ext+"/projects/{id}", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.projects[r.PathValue("id")]
		if !ok {
			writeJSON(w, 404, obj{"message": "Project not found"})
			return
		}
		if p["default"] == true {
			writeJSON(w, 409, obj{"message": "The default project cannot be updated"})
			return
		}
		var in obj
		_ = json.NewDecoder(r.Body).Decode(&in)
		if v, ok := in["name"]; ok && v != "" {
			if nameTaken(fmt.Sprint(v), p["id"].(string)) {
				writeJSON(w, 400, obj{"message": "duplicate name"})
				return
			}
			p["name"] = v
		}
		if v, ok := in["description"]; ok {
			p["description"] = v
		}
		if v, ok := in["status"]; ok && v != "" {
			p["status"] = rawKey(fmt.Sprint(v))
		}
		if v, ok := in["types"]; ok {
			p["types"] = rawTypes(v)
		}
		if v, ok := in["unitIds"]; ok {
			ids, _ := v.([]any)
			if !setUnits(p, ids) {
				writeJSON(w, 400, obj{"message": "unknown unit id"})
				return
			}
		}
		writeJSON(w, 200, p)
	}))
	api.HandleFunc("DELETE "+ext+"/projects/{id}", projectGuard(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		p, ok := s.projects[id]
		if !ok {
			writeJSON(w, 404, obj{"message": "Project not found"})
			return
		}
		if p["default"] == true {
			writeJSON(w, 409, obj{"message": "The default project cannot be deleted"})
			return
		}
		delete(s.projects, id)
		writeJSON(w, 200, obj{"id": id, "deleted": true})
	}))

	registerGaps(api, s, ext)
	registerAutomations(api, s, ext)
	registerIntegrations(api, s, ext)

	// Mock only (not in the API): make the next N GET requests fail with a status, the way an
	// overloaded upstream does (502 "Upstream service unavailable", 504). Used to test retries.
	var failMu sync.Mutex
	failLeft, failStatus := 0, 0
	mux.HandleFunc("POST "+ext+"/_mock/fail-next-gets", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("count"))
		st, _ := strconv.Atoi(r.URL.Query().Get("status"))
		failMu.Lock()
		failLeft, failStatus = n, st
		failMu.Unlock()
		writeJSON(w, 200, obj{"ok": true})
	})

	mux.Handle(ext+"/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			writeJSON(w, 401, obj{"message": "Invalid or missing token"})
			return
		}
		if r.Method == http.MethodGet {
			failMu.Lock()
			fail := failLeft > 0
			if fail {
				failLeft--
			}
			st := failStatus
			failMu.Unlock()
			if fail {
				log.Printf("mock: injected %d for %s %s", st, r.Method, r.URL.RequestURI())
				writeJSON(w, st, obj{"message": "Upstream service unavailable"})
				return
			}
		}
		api.ServeHTTP(w, r)
	}))

	logged := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s project=%q", r.Method, r.URL.RequestURI(), r.Header.Get("x-project-id"))
		mux.ServeHTTP(w, r)
	})
	log.Printf("Blast mock API listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, logged))
}

// rawRules echoes rules back with raw enum keys, like the real backend may.
func rawRules(v any) any {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]obj, 0, len(list))
	for _, item := range list {
		m, _ := item.(map[string]any)
		out = append(out, obj{"identifier": rawKey(fmt.Sprint(m["identifier"])), "operator": rawKey(fmt.Sprint(m["operator"])), "values": m["values"]})
	}
	return out
}
