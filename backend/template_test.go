// Package template_test checks invariants of template.yml that sam validate
// does not catch: every API route needs a CORS preflight, the auth of each
// route is reviewed, throttling overrides point at real routes, API Gateway
// errors stay readable by the browser and the leaderboard rebuild is triggered.
package template_test

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	apiResource       = "CopaGuruApi"
	preflightFunction = "CorsPreflightFunction"
	defaultAuthorizer = "BearerTokenAuthorizer"
)

// expectedRouteAuth is the reviewed list of API routes and their authorizer.
// Adding, removing or changing the auth of a route must update this table
// (and the route table in README.md), so the change is a deliberate decision.
var expectedRouteAuth = map[string]string{
	"GET /health":                             "NONE",
	"POST /auth/google":                       "NONE",
	"POST /auth/refresh":                      "NONE",
	"POST /auth/logout":                       "BearerTokenAuthorizer",
	"GET /auth/me":                            "BearerTokenAuthorizer",
	"GET /leaderboard":                        "NONE",
	"GET /leaderboard/{userId}":               "NONE",
	"GET /matches":                            "NONE",
	"GET /matches/{matchNumber}":              "NONE",
	"PUT /predictions/batch":                  "BearerTokenAuthorizer",
	"GET /predictions/me":                     "BearerTokenAuthorizer",
	"GET /predictions/match/{matchNumber}":    "NONE",
	"PUT /admin/matches/{matchNumber}/result": "BasicAuthorizer",
}

// strictRoutes must have a throttling override below the stage default.
var strictRoutes = []string{
	"POST /auth/google",
	"POST /auth/refresh",
	"PUT /predictions/batch",
}

type route struct {
	Function string
	Method   string // upper case
	Path     string
	Auth     string
	Api      string
}

func (r route) key() string { return r.Method + " " + r.Path }

// loadTemplate parses template.yml into plain Go values. CloudFormation short
// tags become their long form ({"Ref": x}, {"Fn::GetAtt": x}, ...).
func loadTemplate(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("template.yml")
	if err != nil {
		t.Fatalf("read template.yml: %v", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse template.yml: %v", err)
	}
	tpl, ok := toValue(doc.Content[0]).(map[string]any)
	if !ok {
		t.Fatal("template.yml is not a mapping")
	}
	return tpl
}

func toValue(n *yaml.Node) any {
	var v any
	switch n.Kind {
	case yaml.MappingNode:
		m := make(map[string]any, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			m[n.Content[i].Value] = toValue(n.Content[i+1])
		}
		v = m
	case yaml.SequenceNode:
		s := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			s = append(s, toValue(c))
		}
		v = s
	case yaml.AliasNode:
		return toValue(n.Alias)
	default:
		v = n.Value
	}
	if strings.HasPrefix(n.Tag, "!") && !strings.HasPrefix(n.Tag, "!!") {
		name := strings.TrimPrefix(n.Tag, "!")
		if name != "Ref" && name != "Condition" {
			name = "Fn::" + name
		}
		return map[string]any{name: v}
	}
	return v
}

func get(v any, path ...string) any {
	for _, p := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[p]
	}
	return v
}

func str(v any, path ...string) string {
	s, _ := get(v, path...).(string)
	return s
}

func resources(t *testing.T, tpl map[string]any) map[string]any {
	t.Helper()
	res, ok := tpl["Resources"].(map[string]any)
	if !ok {
		t.Fatal("template has no Resources")
	}
	return res
}

// apiRoutes returns every Api event of every function, sorted.
func apiRoutes(t *testing.T, tpl map[string]any) []route {
	t.Helper()
	var routes []route
	for name, res := range resources(t, tpl) {
		if str(res, "Type") != "AWS::Serverless::Function" {
			continue
		}
		events, _ := get(res, "Properties", "Events").(map[string]any)
		for _, ev := range events {
			if str(ev, "Type") != "Api" {
				continue
			}
			auth := str(ev, "Properties", "Auth", "Authorizer")
			if auth == "" {
				auth = defaultAuthorizer
			}
			routes = append(routes, route{
				Function: name,
				Method:   strings.ToUpper(str(ev, "Properties", "Method")),
				Path:     str(ev, "Properties", "Path"),
				Auth:     auth,
				Api:      str(ev, "Properties", "RestApiId", "Ref"),
			})
		}
	}
	sort.Slice(routes, func(i, j int) bool { return routes[i].key() < routes[j].key() })
	return routes
}

func TestDefaultAuthorizerIsBearer(t *testing.T) {
	tpl := loadTemplate(t)
	if got := str(tpl, "Globals", "Api", "Auth", "DefaultAuthorizer"); got != defaultAuthorizer {
		t.Fatalf("Globals.Api.Auth.DefaultAuthorizer = %q, want %q (routes must be private unless marked NONE)", got, defaultAuthorizer)
	}
}

func TestEveryApiRouteHasCorsPreflight(t *testing.T) {
	routes := apiRoutes(t, loadTemplate(t))
	if len(routes) == 0 {
		t.Fatal("no Api events found")
	}

	preflight := map[string]bool{}
	served := map[string]bool{}
	for _, r := range routes {
		if r.Api != apiResource {
			t.Errorf("%s (%s): RestApiId must be !Ref %s, got %q", r.key(), r.Function, apiResource, r.Api)
		}
		if r.Method == "OPTIONS" {
			if r.Function != preflightFunction {
				t.Errorf("OPTIONS %s is handled by %s; only %s may answer OPTIONS", r.Path, r.Function, preflightFunction)
			}
			if r.Auth != "NONE" {
				t.Errorf("OPTIONS %s must use Authorizer NONE (browsers send preflights without credentials), got %s", r.Path, r.Auth)
			}
			preflight[r.Path] = true
			continue
		}
		served[r.Path] = true
	}

	for path := range served {
		if !preflight[path] {
			t.Errorf("route %s has no OPTIONS event in %s: browsers will fail the CORS preflight", path, preflightFunction)
		}
	}
	for path := range preflight {
		if !served[path] {
			t.Errorf("OPTIONS %s in %s has no matching route; remove it", path, preflightFunction)
		}
	}
}

func TestRouteAuthMatchesReviewedTable(t *testing.T) {
	got := map[string]string{}
	for _, r := range apiRoutes(t, loadTemplate(t)) {
		if r.Method == "OPTIONS" {
			continue
		}
		if prev, dup := got[r.key()]; dup {
			t.Errorf("route %s declared twice (%s and %s)", r.key(), prev, r.Auth)
		}
		got[r.key()] = r.Auth
	}

	for key, want := range expectedRouteAuth {
		if have, ok := got[key]; !ok {
			t.Errorf("reviewed route %s is missing from template.yml", key)
		} else if have != want {
			t.Errorf("route %s uses authorizer %s, reviewed table says %s", key, have, want)
		}
	}
	for key, have := range got {
		if _, ok := expectedRouteAuth[key]; !ok {
			t.Errorf("route %s (authorizer %s) is not in the reviewed table: add it to expectedRouteAuth and README.md", key, have)
		}
		if strings.Contains(key, " /admin/") && have != "BasicAuthorizer" {
			t.Errorf("admin route %s must use BasicAuthorizer, got %s", key, have)
		}
	}
}

func paramDefault(t *testing.T, tpl map[string]any, ref any) float64 {
	t.Helper()
	name := str(ref, "Ref")
	if name == "" {
		t.Fatalf("throttling value %v must be a !Ref to a parameter", ref)
	}
	def := str(tpl, "Parameters", name, "Default")
	f, err := strconv.ParseFloat(def, 64)
	if err != nil {
		t.Fatalf("parameter %s default %q is not a number", name, def)
	}
	return f
}

// decodeResourcePath turns "/auth~1google" into "/auth/google".
func decodeResourcePath(p string) string {
	return "/" + strings.ReplaceAll(strings.TrimPrefix(p, "/"), "~1", "/")
}

func TestThrottlingMethodSettings(t *testing.T) {
	tpl := loadTemplate(t)
	api := get(resources(t, tpl), apiResource)
	settings, _ := get(api, "Properties", "MethodSettings").([]any)
	if len(settings) == 0 {
		t.Fatalf("%s has no MethodSettings: throttling is not configured", apiResource)
	}

	existing := map[string]bool{}
	for _, r := range apiRoutes(t, tpl) {
		existing[r.key()] = true
	}

	var defaultRate, defaultBurst float64
	overrides := map[string][2]float64{}
	for i, s := range settings {
		rp, method := str(s, "ResourcePath"), str(s, "HttpMethod")
		rate := paramDefault(t, tpl, get(s, "ThrottlingRateLimit"))
		burst := paramDefault(t, tpl, get(s, "ThrottlingBurstLimit"))
		if burst < rate {
			t.Errorf("MethodSettings[%d] %s %s: burst %v below rate %v", i, method, rp, burst, rate)
		}
		if rp == "/*" && method == "*" {
			defaultRate, defaultBurst = rate, burst
			continue
		}
		if strings.Contains(strings.TrimPrefix(rp, "/"), "/") {
			t.Errorf("MethodSettings[%d] ResourcePath %q must encode inner slashes as ~1", i, rp)
		}
		key := method + " " + decodeResourcePath(rp)
		if !existing[key] {
			t.Errorf("MethodSettings[%d] targets %s, which is not a route: the stage update would fail", i, key)
		}
		overrides[key] = [2]float64{rate, burst}
	}

	if defaultRate != 100 || defaultBurst != 200 {
		t.Errorf("stage default throttling = %v rps / burst %v, want 100 / 200", defaultRate, defaultBurst)
	}

	required := append([]string{}, strictRoutes...)
	for key := range existing {
		if strings.Contains(key, " /admin/") && !strings.HasPrefix(key, "OPTIONS ") {
			required = append(required, key)
		}
	}
	for _, key := range required {
		if !existing[key] {
			continue // not implemented yet
		}
		o, ok := overrides[key]
		if !ok {
			t.Errorf("route %s needs a stricter throttling override in MethodSettings", key)
			continue
		}
		if o[0] >= defaultRate || o[1] >= defaultBurst {
			t.Errorf("override for %s (%v / %v) is not stricter than the default (%v / %v)", key, o[0], o[1], defaultRate, defaultBurst)
		}
	}
}

func TestGatewayResponsesAreReadableByTheBrowser(t *testing.T) {
	tpl := loadTemplate(t)
	responses, _ := get(tpl, "Globals", "Api", "GatewayResponses").(map[string]any)
	for _, name := range []string{"DEFAULT_4XX", "DEFAULT_5XX", "THROTTLED"} {
		t.Run(name, func(t *testing.T) {
			resp := responses[name]
			if resp == nil {
				t.Fatalf("GatewayResponses.%s is missing", name)
			}
			headers, _ := get(resp, "ResponseParameters", "Headers").(map[string]any)
			if got := fmt.Sprint(headers["Access-Control-Allow-Origin"]); got != "method.request.header.Origin" {
				t.Errorf("Access-Control-Allow-Origin = %q, want method.request.header.Origin", got)
			}
			if _, ok := headers["Access-Control-Allow-Credentials"]; ok {
				t.Error("gateway responses echo any Origin, so they must never allow credentials")
			}
			for h, v := range headers {
				s, _ := v.(string)
				literal := len(s) >= 2 && strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")
				if !literal && !strings.HasPrefix(s, "method.request.") {
					t.Errorf("header %s value %q is neither a quoted literal nor a method.request mapping", h, s)
				}
			}
		})
	}
	if got := str(responses, "THROTTLED", "StatusCode"); got != "429" {
		t.Errorf("THROTTLED StatusCode = %q, want 429", got)
	}
}

func TestRebuildLeaderboardTriggers(t *testing.T) {
	const worker = "RebuildLeaderboardFunction"
	res := resources(t, loadTemplate(t))

	if got := str(res, worker, "Properties", "Timeout"); got != "30" {
		t.Errorf("%s Timeout = %q, want 30", worker, got)
	}

	var schedules []string
	events, _ := get(res, worker, "Properties", "Events").(map[string]any)
	for _, ev := range events {
		if str(ev, "Type") == "Schedule" {
			schedules = append(schedules, str(ev, "Properties", "Schedule"))
		}
	}
	if len(schedules) != 1 || schedules[0] != "cron(0 4 * * ? *)" {
		t.Errorf("%s schedules = %v, want only cron(0 4 * * ? *)", worker, schedules)
	}

	caller := get(res, "CalculateScoresFunction", "Properties")
	if got := str(caller, "Environment", "Variables", "REBUILD_LEADERBOARD_FUNCTION", "Ref"); got != worker {
		t.Errorf("REBUILD_LEADERBOARD_FUNCTION references %q, want %s", got, worker)
	}
	allowed := false
	policies, _ := get(caller, "Policies").([]any)
	for _, p := range policies {
		if str(p, "LambdaInvokePolicy", "FunctionName", "Ref") == worker {
			allowed = true
		}
	}
	if !allowed {
		t.Errorf("CalculateScoresFunction has no LambdaInvokePolicy for %s", worker)
	}
}
