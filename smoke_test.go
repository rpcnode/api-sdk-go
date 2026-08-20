package rpcnode_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	rpcnode "github.com/rpcnode/api-sdk-go"
)

func loadEnv(t *testing.T) {
	t.Helper()

	candidates := []string{
		".env",
		filepath.Join("..", ".env"),
	}

	for _, file := range candidates {
		f, err := os.Open(file)
		if err != nil {
			continue
		}

		sc := bufio.NewScanner(f)

		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())

			if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
				continue
			}

			parts := strings.SplitN(line, "=", 2)
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			val = strings.Trim(val, `"'`)

			if os.Getenv(key) == "" {
				_ = os.Setenv(key, val)
			}
		}

		_ = f.Close()
	}
}

func envFlag(name string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))

	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func liveClient(t *testing.T) *rpcnode.Client {
	t.Helper()
	loadEnv(t)

	base := os.Getenv("PUBLIC_API_BASE")
	if base == "" {
		base = "https://api.rpcnode.dev"
	}

	key := os.Getenv("PUBLIC_API_KEY")
	secret := os.Getenv("PUBLIC_API_SECRET")

	if key == "" || secret == "" {
		t.Skip("PUBLIC_API_KEY/SECRET required")
	}

	return rpcnode.NewClient(base, key, secret)
}

func asMap(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok || m == nil {
		return map[string]any{}
	}

	return m
}

func firstEndpointID(res map[string]any) int {
	raw := res["endpoints"]
	if raw == nil {
		raw = res["items"]
	}

	list, _ := raw.([]any)
	if len(list) == 0 {
		return 0
	}

	id, _ := asMap(list[0])["id"].(float64)

	return int(id)
}

func firstPayment(res map[string]any) (string, string) {
	list, _ := res["items"].([]any)
	if len(list) == 0 {
		return "", ""
	}

	row := asMap(list[0])
	pid, _ := row["payment_id"].(string)
	if pid == "" {
		pid, _ = row["id"].(string)
	}

	oid, _ := row["order_id"].(string)

	return pid, oid
}

func TestSmokeReads(t *testing.T) {
	c := liveClient(t)

	account, err := c.GetAccount()
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}

	if account["ok"] != true {
		t.Fatalf("GetAccount ok=false: %#v", account)
	}

	if _, ok := account["user_id"].(float64); !ok {
		t.Fatalf("user_id missing: %#v", account)
	}

	usage, err := c.GetAccountUsage(7)
	if err != nil {
		t.Fatalf("GetAccountUsage: %v", err)
	}

	if usage["ok"] != true {
		t.Fatalf("GetAccountUsage ok=false: %#v", usage)
	}

	networks, err := c.ListAvailableNetworks()
	if err != nil {
		t.Fatalf("ListAvailableNetworks: %v", err)
	}

	if _, ok := networks["networks"].([]any); !ok {
		t.Fatalf("networks missing: %#v", networks)
	}

	endpoints, err := c.ListEndpoints()
	if err != nil {
		t.Fatalf("ListEndpoints: %v", err)
	}

	if endpoints["ok"] != true {
		t.Fatalf("ListEndpoints ok=false: %#v", endpoints)
	}

	days := 7
	ws, err := c.GetWorkspaceUsage(&days)
	if err != nil {
		t.Fatalf("GetWorkspaceUsage: %v", err)
	}

	if ws["ok"] != true {
		t.Fatalf("GetWorkspaceUsage ok=false: %#v", ws)
	}

	if eid := firstEndpointID(endpoints); eid > 0 {
		eu, err := c.GetEndpointUsage(eid, &days)
		if err != nil {
			t.Fatalf("GetEndpointUsage: %v", err)
		}

		if eu["ok"] != true {
			t.Fatalf("GetEndpointUsage ok=false: %#v", eu)
		}
	}

	aw, err := c.GetAddressWatchAccount()
	if err != nil {
		t.Fatalf("GetAddressWatchAccount: %v", err)
	}

	if aw["ok"] != true {
		t.Fatalf("GetAddressWatchAccount ok=false: %#v", aw)
	}

	addrs, err := c.ListAddresses(map[string]any{"per_page": 5})
	if err != nil {
		t.Fatalf("ListAddresses: %v", err)
	}

	if _, ok := addrs["items"].([]any); !ok {
		t.Fatalf("addresses items missing: %#v", addrs)
	}

	events, err := c.ListEvents(map[string]any{"per_page": 5})
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}

	if _, ok := events["items"].([]any); !ok {
		t.Fatalf("events items missing: %#v", events)
	}

	wh, err := c.GetWebhook()
	if err != nil {
		t.Fatalf("GetWebhook: %v", err)
	}

	if wh["ok"] != true {
		t.Fatalf("GetWebhook ok=false: %#v", wh)
	}

	payments, err := c.ListPayments(map[string]any{"per_page": 5})
	if err != nil {
		t.Fatalf("ListPayments: %v", err)
	}

	if _, ok := payments["items"].([]any); !ok {
		t.Fatalf("payments items missing: %#v", payments)
	}

	network := os.Getenv("PUBLIC_API_TEST_NETWORK")
	if network == "" {
		network = "tron-nile"
	}

	tokens, err := c.ListNetworkTokens(network, true)
	if err != nil {
		t.Fatalf("ListNetworkTokens: %v", err)
	}

	if _, ok := tokens["items"].([]any); !ok {
		t.Fatalf("network tokens items missing: %#v", tokens)
	}

	pid, oid := firstPayment(payments)
	if pid == "" {
		return
	}

	got, err := c.GetPayment(pid)
	if err != nil {
		t.Fatalf("GetPayment: %v", err)
	}

	if got["ok"] != true {
		t.Fatalf("GetPayment ok=false: %#v", got)
	}

	if oid == "" {
		return
	}

	byOrder, err := c.GetPaymentByOrderID(oid)
	if err != nil {
		t.Fatalf("GetPaymentByOrderID: %v", err)
	}

	if byOrder["ok"] != true {
		t.Fatalf("GetPaymentByOrderID ok=false: %#v", byOrder)
	}
}

func TestSmokeMutate(t *testing.T) {
	if !envFlag("PUBLIC_API_SMOKE_MUTATE") {
		t.Skip("PUBLIC_API_SMOKE_MUTATE=1 required")
	}

	c := liveClient(t)
	listed, err := c.ListEndpoints()
	if err != nil {
		t.Fatalf("ListEndpoints: %v", err)
	}

	eid := firstEndpointID(listed)
	if eid == 0 {
		t.Skip("no endpoints")
	}

	raw := listed["endpoints"]
	if raw == nil {
		raw = listed["items"]
	}

	list, _ := raw.([]any)
	var current map[string]any

	for _, item := range list {
		row := asMap(item)
		id, _ := row["id"].(float64)
		if int(id) == eid {
			current = row
			break
		}
	}

	origStatus := "active"
	if current["status"] == "paused" {
		origStatus = "paused"
	}

	origIPs := []string{}
	if ips, ok := current["allowed_ips"].([]any); ok {
		for _, ip := range ips {
			if s, ok := ip.(string); ok {
				origIPs = append(origIPs, s)
			}
		}
	}

	defer func() {
		_, _ = c.UpdateEndpointStatus(eid, origStatus)
		_, _ = c.UpdateEndpointAllowedIPs(eid, origIPs)
	}()

	if _, err := c.UpdateEndpointStatus(eid, "paused"); err != nil {
		t.Fatalf("UpdateEndpointStatus paused: %v", err)
	}

	if _, err := c.UpdateEndpointStatus(eid, "active"); err != nil {
		t.Fatalf("UpdateEndpointStatus active: %v", err)
	}

	if _, err := c.UpdateEndpointAllowedIPs(eid, origIPs); err != nil {
		t.Fatalf("UpdateEndpointAllowedIPs: %v", err)
	}

	nets, err := c.ListAvailableNetworks()
	if err != nil {
		t.Fatalf("ListAvailableNetworks: %v", err)
	}

	body := map[string]any{"name": "sdk-smoke-" + strconv.FormatInt(time.Now().Unix(), 10)}
	if nlist, ok := nets["networks"].([]any); ok {
		for _, n := range nlist {
			row := asMap(n)
			if row["slug"] == "tron" {
				body["network_id"] = row["id"]
				body["env_slug"] = "nile"
				break
			}
		}
	}

	if _, err := c.CreateEndpoint(body); err != nil {
		apiErr, ok := err.(*rpcnode.APIError)
		if !ok || apiErr.Status != 400 || !strings.Contains(strings.ToLower(apiErr.Message), "limit") {
			t.Fatalf("CreateEndpoint: %v", err)
		}
	}

	wh, err := c.GetWebhook()
	if err != nil {
		t.Fatalf("GetWebhook: %v", err)
	}

	webhook := asMap(wh["webhook"])
	setBody := map[string]any{"enabled": webhook["enabled"] == true}
	if url, ok := webhook["url"].(string); ok && url != "" {
		setBody["url"] = url
	}

	if events, ok := webhook["events"].(map[string]any); ok {
		setBody["events"] = events
	}

	if _, err := c.SetWebhook(setBody); err != nil {
		t.Fatalf("SetWebhook: %v", err)
	}

	network := os.Getenv("PUBLIC_API_TEST_NETWORK")
	if network == "" {
		network = "tron-nile"
	}

	address := os.Getenv("PUBLIC_API_TEST_ADDRESS")
	if address == "" {
		address = "TNdoZ3TBwcpMM1cx6VEabi4CeLxysGkq1b"
	}

	added, err := c.AddAddress(network, address)
	if err != nil {
		t.Fatalf("AddAddress: %v", err)
	}

	watchID, _ := asMap(added["address"])["watch_id"].(string)
	if watchID == "" {
		t.Fatalf("watch_id missing: %#v", added)
	}

	if _, err := c.DeleteAddress(watchID); err != nil {
		t.Fatalf("DeleteAddress: %v", err)
	}
}

func TestSmokeCreatePayment(t *testing.T) {
	if !envFlag("PUBLIC_API_SMOKE_CREATE_PAYMENT") {
		t.Skip("PUBLIC_API_SMOKE_CREATE_PAYMENT=1 required")
	}

	c := liveClient(t)
	network := os.Getenv("PUBLIC_API_TEST_NETWORK")
	if network == "" {
		network = "tron-nile"
	}

	address := os.Getenv("PUBLIC_API_TEST_ADDRESS")
	if address == "" {
		address = "TNdoZ3TBwcpMM1cx6VEabi4CeLxysGkq1b"
	}

	addrs, err := c.ListAddresses(map[string]any{"per_page": 20, "network_slug": network})
	if err == nil {
		if items, ok := addrs["items"].([]any); ok {
			for _, item := range items {
				if a, ok := asMap(item)["address"].(string); ok && a != "" {
					address = a
					break
				}
			}
		}
	}

	orderID := "sdk-smoke-" + strconv.FormatInt(time.Now().Unix(), 10)
	created, err := c.CreatePayment(map[string]any{
		"network_slug": network,
		"address":      address,
		"order_id":     orderID,
		"amount":       "1",
		"token_symbol": "USDT",
		"ttl_seconds":  600,
	})
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}

	pid, _ := asMap(created["payment"])["payment_id"].(string)
	if pid == "" {
		t.Fatalf("payment_id missing: %#v", created)
	}

	if _, err := c.GetPayment(pid); err != nil {
		t.Fatalf("GetPayment: %v", err)
	}

	if _, err := c.GetPaymentByOrderID(orderID); err != nil {
		t.Fatalf("GetPaymentByOrderID: %v", err)
	}
}
