package rpcnode

import (
	"strings"
	"testing"
)

const (
	testTS        int64 = 1700000000
	testSecret          = "test_secret"
	testAPIKey          = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
	postBody            = `{"network_slug":"tron-nile","order_id":"ord_1"}`
	emptyHash           = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	postSig             = "324bb613dba10a847d030004c5a0f2fc219c020280938c5fada98a653b604dea"
	getAccountSig       = "42b374d185e1914d4ce7471a30c69f3c0241c013c065a715eeb840d91aa4a0bd"
	getTokensSig        = "155f342d368be859c3b784cf8d76b72040f78cd4b063943f9f1e9fed3e41d9e2"
)

func TestSignPostPayments(t *testing.T) {
	signed := SignRequest(testAPIKey, testSecret, "POST", "/v1/payments", postBody, testTS)

	if Sha256Hex(postBody) != "67e0c06f80b54b361f03ec8fbd8c5414c9d70aeeebf9deefd9f424f2b5b821d2" {
		t.Fatalf("body hash: %s", Sha256Hex(postBody))
	}

	if signed.Headers["X-Api-Key"] != testAPIKey {
		t.Fatalf("api key: %s", signed.Headers["X-Api-Key"])
	}

	if signed.Headers["X-Timestamp"] != "1700000000" {
		t.Fatalf("timestamp: %s", signed.Headers["X-Timestamp"])
	}

	if signed.Headers["X-Signature"] != postSig {
		t.Fatalf("signature: %s", signed.Headers["X-Signature"])
	}

	if signed.Headers["Content-Type"] != "application/json" {
		t.Fatalf("content-type: %s", signed.Headers["Content-Type"])
	}
}

func TestSignGetAccountEmptyBody(t *testing.T) {
	signed := SignRequest(testAPIKey, testSecret, "get", "/v1/account", "", testTS)

	if Sha256Hex("") != emptyHash {
		t.Fatalf("empty hash: %s", Sha256Hex(""))
	}

	if signed.Headers["X-Signature"] != getAccountSig {
		t.Fatalf("signature: %s", signed.Headers["X-Signature"])
	}

	if _, ok := signed.Headers["Content-Type"]; ok {
		t.Fatal("Content-Type should be omitted for empty body")
	}
}

func TestSignStripsQueryString(t *testing.T) {
	signed := SignRequest(
		testAPIKey,
		testSecret,
		"GET",
		"/v1/network-tokens?network_slug=tron-nile&include_native=1",
		"",
		testTS,
	)

	if signed.SignPath != "/v1/network-tokens" {
		t.Fatalf("sign path: %s", signed.SignPath)
	}

	if signed.RequestPath != "/v1/network-tokens?network_slug=tron-nile&include_native=1" {
		t.Fatalf("request path: %s", signed.RequestPath)
	}

	if signed.Headers["X-Signature"] != getTokensSig {
		t.Fatalf("signature: %s", signed.Headers["X-Signature"])
	}
}

func TestCanonicalMatchesServer(t *testing.T) {
	canonical := BuildCanonicalString(testTS, "POST", "/v1/payments", Sha256Hex(postBody))
	want := "1700000000\nPOST\n/v1/payments\n67e0c06f80b54b361f03ec8fbd8c5414c9d70aeeebf9deefd9f424f2b5b821d2"

	if canonical != want {
		t.Fatalf("canonical:\n%s", canonical)
	}
}

func TestQueryEncodesBoolsAs10(t *testing.T) {
	q := (&Client{}).query(map[string]any{
		"network_slug":   "tron-nile",
		"include_native": true,
	})

	if !strings.Contains(q, "include_native=1") {
		t.Fatalf("query: %s", q)
	}

	if strings.Contains(q, "include_native=true") {
		t.Fatalf("query leaked true: %s", q)
	}
}
