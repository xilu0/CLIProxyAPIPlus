package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// newTestServer creates an httptest server with a handler map.
func newTestServer(t *testing.T, routes map[string]http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, handler)
	}
	return httptest.NewServer(mux)
}

// newTestClient creates a KiroShopClient pointed at the test server.
func newTestClient(t *testing.T, serverURL string) *KiroShopClient {
	t.Helper()
	c := NewKiroShopClient("test@example.com", "testpass")
	c.baseURL = serverURL
	c.token = "test-token"
	c.tokenExpiry = time.Now().Add(1 * time.Hour).Unix()
	return c
}

// --- T009: Login tests ---

func TestKiroShopClient_Login_Success(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/auth/login": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				t.Errorf("Login: expected POST, got %s", r.Method)
			}
			var req KiroShopLoginRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decoding login body: %v", err)
			}
			if req.Email != "test@example.com" {
				t.Errorf("Login: expected email test@example.com, got %s", req.Email)
			}
			resp := KiroShopLoginResponse{
				Success: true,
				Token:   "eyJhbGciOiJIUzI1NiJ9.eyJleHAiOjk5OTk5OTk5OTl9.sig",
				User:    KiroShopUser{ID: 1, Email: "test@example.com"},
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
		},
	})
	defer ts.Close()

	c := NewKiroShopClient("test@example.com", "testpass")
	c.baseURL = ts.URL

	if err := c.Login(); err != nil {
		t.Fatalf("Login() error: %v", err)
	}
	if c.token == "" {
		t.Error("Login: token should be set")
	}
	if c.tokenExpiry == 0 {
		t.Error("Login: tokenExpiry should be set")
	}
}

func TestKiroShopClient_Login_InvalidCreds(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/auth/login": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"detail":"invalid credentials"}`))
		},
	})
	defer ts.Close()

	c := NewKiroShopClient("bad@example.com", "wrong")
	c.baseURL = ts.URL

	err := c.Login()
	if err == nil {
		t.Fatal("Login() should fail with invalid creds")
	}
}

func TestKiroShopClient_Login_ServerError(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/auth/login": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`internal error`))
		},
	})
	defer ts.Close()

	c := NewKiroShopClient("test@example.com", "testpass")
	c.baseURL = ts.URL

	err := c.Login()
	if err == nil {
		t.Fatal("Login() should fail on server error")
	}
}

// --- T010: GetProducts tests ---

func TestKiroShopClient_GetProducts_WithStock(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/products": func(w http.ResponseWriter, r *http.Request) {
			products := []KiroShopProduct{
				{ID: 1, Name: "Product A", Stock: 5, QuotaType: "10k"},
				{ID: 2, Name: "Product B", Stock: 0, QuotaType: "10k"},
			}
			json.NewEncoder(w).Encode(products)
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	products, err := c.GetProducts()
	if err != nil {
		t.Fatalf("GetProducts() error: %v", err)
	}
	if len(products) != 2 {
		t.Fatalf("GetProducts: expected 2 products, got %d", len(products))
	}
	if products[0].Stock != 5 {
		t.Errorf("GetProducts: product 0 stock = %d, want 5", products[0].Stock)
	}
}

func TestKiroShopClient_GetProducts_EmptyList(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/products": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode([]KiroShopProduct{})
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	products, err := c.GetProducts()
	if err != nil {
		t.Fatalf("GetProducts() error: %v", err)
	}
	if len(products) != 0 {
		t.Errorf("GetProducts: expected empty list, got %d", len(products))
	}
}

func TestKiroShopClient_GetProducts_NoStock(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/products": func(w http.ResponseWriter, r *http.Request) {
			products := []KiroShopProduct{
				{ID: 3, Name: "Product C", Stock: 0},
			}
			json.NewEncoder(w).Encode(products)
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	products, err := c.GetProducts()
	if err != nil {
		t.Fatalf("GetProducts() error: %v", err)
	}
	if products[0].Stock != 0 {
		t.Errorf("GetProducts: expected stock 0, got %d", products[0].Stock)
	}
}

// --- T011: GetOrder tests ---

func TestKiroShopClient_GetOrder_Success(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365": func(w http.ResponseWriter, r *http.Request) {
			order := KiroShopOrder{
				ID:          1365,
				ProductID:   3,
				ProductName: "1W积分(质保3天)",
				Deliveries: []KiroShopDelivery{
					{ID: 1198, OrderID: 1365, AccountIDs: []int{5059, 5055}},
				},
			}
			json.NewEncoder(w).Encode(order)
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	order, err := c.GetOrder(1365)
	if err != nil {
		t.Fatalf("GetOrder() error: %v", err)
	}
	if order.ID != 1365 {
		t.Errorf("GetOrder: expected ID 1365, got %d", order.ID)
	}
	if order.ProductID != 3 {
		t.Errorf("GetOrder: expected ProductID 3, got %d", order.ProductID)
	}
	if len(order.Deliveries) != 1 {
		t.Fatalf("GetOrder: expected 1 delivery, got %d", len(order.Deliveries))
	}
}

func TestKiroShopClient_GetOrder_NotFound(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/9999": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"detail":"order not found"}`))
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	_, err := c.GetOrder(9999)
	if err == nil {
		t.Fatal("GetOrder() should fail for non-existent order")
	}
}

// --- T012: IsTokenExpiringSoon tests ---

func TestKiroShopClient_IsTokenExpiringSoon(t *testing.T) {
	tests := []struct {
		name     string
		expiry   int64
		expected bool
	}{
		{
			name:     "Expired",
			expiry:   time.Now().Add(-1 * time.Hour).Unix(),
			expected: true,
		},
		{
			name:     "AboutToExpire",
			expiry:   time.Now().Add(2 * time.Minute).Unix(),
			expected: true,
		},
		{
			name:     "Valid",
			expiry:   time.Now().Add(2 * time.Hour).Unix(),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &KiroShopClient{tokenExpiry: tt.expiry}
			if got := c.IsTokenExpiringSoon(); got != tt.expected {
				t.Errorf("IsTokenExpiringSoon() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// --- T018: BatchReplaceBanned tests ---

func TestKiroShopClient_BatchReplaceBanned_Success(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/batch-replace-banned": func(w http.ResponseWriter, r *http.Request) {
			var req KiroShopBatchReplaceRequest
			json.NewDecoder(r.Body).Decode(&req)
			if req.DeliveryID != 1198 {
				t.Errorf("expected delivery_id 1198, got %d", req.DeliveryID)
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"success":true}`))
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	success, _, err := c.BatchReplaceBanned(1365, 1198)
	if err != nil {
		t.Fatalf("BatchReplaceBanned() error: %v", err)
	}
	if !success {
		t.Error("BatchReplaceBanned: expected success")
	}
}

func TestKiroShopClient_BatchReplaceBanned_InsufficientStock(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/batch-replace-banned": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"detail":"号池库存不足，需要5个，当前可用0个"}`))
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	success, detail, err := c.BatchReplaceBanned(1365, 1198)
	if err != nil {
		t.Fatalf("BatchReplaceBanned() error: %v", err)
	}
	if success {
		t.Error("BatchReplaceBanned: should not be success")
	}
	if detail == "" {
		t.Error("BatchReplaceBanned: detail should not be empty")
	}
}

func TestKiroShopClient_BatchReplaceBanned_ServerError(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/batch-replace-banned": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`internal error`))
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	success, _, err := c.BatchReplaceBanned(1365, 1198)
	if err != nil {
		t.Fatalf("BatchReplaceBanned() unexpected error: %v", err)
	}
	if success {
		t.Error("BatchReplaceBanned: should not be success on 500")
	}
}

// --- T019: ResolveCredentials tests ---

func TestResolveKiroShopCredentials_FromFlags(t *testing.T) {
	email, password, err := ResolveKiroShopCredentials("flag@example.com", "flagpass")
	if err != nil {
		t.Fatalf("ResolveKiroShopCredentials() error: %v", err)
	}
	if email != "flag@example.com" {
		t.Errorf("expected email flag@example.com, got %s", email)
	}
	if password != "flagpass" {
		t.Errorf("expected password flagpass, got %s", password)
	}
}

func TestResolveKiroShopCredentials_FromEnv(t *testing.T) {
	os.Setenv("KIROSHOP_EMAIL", "env@example.com")
	os.Setenv("KIROSHOP_PASSWORD", "envpass")
	defer os.Unsetenv("KIROSHOP_EMAIL")
	defer os.Unsetenv("KIROSHOP_PASSWORD")

	email, password, err := ResolveKiroShopCredentials("", "")
	if err != nil {
		t.Fatalf("ResolveKiroShopCredentials() error: %v", err)
	}
	if email != "env@example.com" {
		t.Errorf("expected email env@example.com, got %s", email)
	}
	if password != "envpass" {
		t.Errorf("expected password envpass, got %s", password)
	}
}

func TestResolveKiroShopCredentials_FlagsOverrideEnv(t *testing.T) {
	os.Setenv("KIROSHOP_EMAIL", "env@example.com")
	os.Setenv("KIROSHOP_PASSWORD", "envpass")
	defer os.Unsetenv("KIROSHOP_EMAIL")
	defer os.Unsetenv("KIROSHOP_PASSWORD")

	email, password, err := ResolveKiroShopCredentials("flag@example.com", "flagpass")
	if err != nil {
		t.Fatalf("ResolveKiroShopCredentials() error: %v", err)
	}
	if email != "flag@example.com" {
		t.Errorf("expected flag email, got %s", email)
	}
	if password != "flagpass" {
		t.Errorf("expected flag password, got %s", password)
	}
}

// --- T020: FindProductStock tests ---

func TestFindProductStock(t *testing.T) {
	products := []KiroShopProduct{
		{ID: 1, Stock: 10},
		{ID: 2, Stock: 0},
		{ID: 3, Stock: 5},
	}

	tests := []struct {
		name      string
		productID int
		expected  int
	}{
		{"FoundWithStock", 1, 10},
		{"FoundNoStock", 2, 0},
		{"FoundWithStock2", 3, 5},
		{"NotFound", 99, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindProductStock(products, tt.productID)
			if got != tt.expected {
				t.Errorf("FindProductStock(%d) = %d, want %d", tt.productID, got, tt.expected)
			}
		})
	}
}

// --- T024: CheckBan tests ---

func TestKiroShopClient_CheckBan_AllBanned(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/check-ban": func(w http.ResponseWriter, r *http.Request) {
			resp := KiroShopCheckBanResponse{
				Success: true,
				Results: []KiroShopBanResult{
					{Email: "a@example.com", Banned: true, Status: "banned", AccountID: 1},
					{Email: "b@example.com", Banned: true, Status: "banned", AccountID: 2},
				},
			}
			json.NewEncoder(w).Encode(resp)
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	result, err := c.CheckBan(1365, 1198)
	if err != nil {
		t.Fatalf("CheckBan() error: %v", err)
	}
	for _, r := range result.Results {
		if !r.Banned {
			t.Errorf("expected all banned, got %s not banned", r.Email)
		}
	}
}

func TestKiroShopClient_CheckBan_NoneBanned(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/check-ban": func(w http.ResponseWriter, r *http.Request) {
			resp := KiroShopCheckBanResponse{
				Success: true,
				Results: []KiroShopBanResult{
					{Email: "a@example.com", Banned: false, Status: "active", AccountID: 1},
				},
			}
			json.NewEncoder(w).Encode(resp)
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	result, err := c.CheckBan(1365, 1198)
	if err != nil {
		t.Fatalf("CheckBan() error: %v", err)
	}
	for _, r := range result.Results {
		if r.Banned {
			t.Errorf("expected none banned, got %s banned", r.Email)
		}
	}
}

func TestKiroShopClient_CheckBan_Mixed(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/check-ban": func(w http.ResponseWriter, r *http.Request) {
			resp := KiroShopCheckBanResponse{
				Success: true,
				Results: []KiroShopBanResult{
					{Email: "a@example.com", Banned: true, Status: "banned", AccountID: 1},
					{Email: "b@example.com", Banned: false, Status: "active", AccountID: 2},
				},
			}
			json.NewEncoder(w).Encode(resp)
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	result, err := c.CheckBan(1365, 1198)
	if err != nil {
		t.Fatalf("CheckBan() error: %v", err)
	}
	if len(result.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result.Results))
	}
	if !result.Results[0].Banned {
		t.Error("first account should be banned")
	}
	if result.Results[1].Banned {
		t.Error("second account should not be banned")
	}
}

func TestKiroShopClient_CheckBan_ServerError(t *testing.T) {
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/orders/1365/check-ban": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`error`))
		},
	})
	defer ts.Close()

	c := newTestClient(t, ts.URL)
	_, err := c.CheckBan(1365, 1198)
	if err == nil {
		t.Fatal("CheckBan() should fail on server error")
	}
}

// --- T029: Re-authentication trigger test ---

func TestKiroShopClient_ReAuth_OnExpiry(t *testing.T) {
	loginCount := 0
	ts := newTestServer(t, map[string]http.HandlerFunc{
		"/shop/api/auth/login": func(w http.ResponseWriter, r *http.Request) {
			loginCount++
			resp := KiroShopLoginResponse{
				Success: true,
				Token:   "eyJhbGciOiJIUzI1NiJ9.eyJleHAiOjk5OTk5OTk5OTl9.sig",
				User:    KiroShopUser{ID: 1, Email: "test@example.com"},
			}
			json.NewEncoder(w).Encode(resp)
		},
	})
	defer ts.Close()

	c := NewKiroShopClient("test@example.com", "testpass")
	c.baseURL = ts.URL
	// Set token as already expiring
	c.token = "old-token"
	c.tokenExpiry = time.Now().Add(-1 * time.Minute).Unix()

	if !c.IsTokenExpiringSoon() {
		t.Fatal("token should be expiring soon")
	}

	// Simulate re-auth
	if err := c.Login(); err != nil {
		t.Fatalf("Login() error: %v", err)
	}
	if loginCount != 1 {
		t.Errorf("expected 1 login call, got %d", loginCount)
	}
	if c.IsTokenExpiringSoon() {
		t.Error("token should not be expiring after re-auth")
	}
}
