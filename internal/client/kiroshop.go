package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

const (
	kiroshopBaseURL       = "https://kiroshop.xyz"
	kiroshopUserAgent     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36"
	kiroshopTokenBuffer   = 300 // re-auth 5 minutes before expiry
	kiroshopRequestTimeout = 30 * time.Second
)

// --- Request/Response types ---

// KiroShopLoginRequest is the login payload.
type KiroShopLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// KiroShopLoginResponse is the login response.
type KiroShopLoginResponse struct {
	Success bool           `json:"success"`
	Token   string         `json:"token"`
	User    KiroShopUser   `json:"user"`
}

// KiroShopUser represents an authenticated user.
type KiroShopUser struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}

// KiroShopProduct represents a product in the inventory.
type KiroShopProduct struct {
	ID             int                      `json:"id"`
	Name           string                   `json:"name"`
	QuotaType      string                   `json:"quota_type"`
	Price          float64                  `json:"price"`
	Stock          int                      `json:"stock"`
	Sold           int                      `json:"sold"`
	WarrantyHours  int                      `json:"warranty_hours"`
	Enabled        int                      `json:"enabled"`
	WholesaleRules []KiroShopWholesaleRule  `json:"wholesale_rules"`
}

// KiroShopWholesaleRule represents a volume discount rule.
type KiroShopWholesaleRule struct {
	MinQty int     `json:"min_qty"`
	Price  float64 `json:"price"`
}

// KiroShopOrder represents an order with deliveries.
type KiroShopOrder struct {
	ID              int                  `json:"id"`
	OrderNo         string               `json:"order_no"`
	UserID          int                  `json:"user_id"`
	ProductID       int                  `json:"product_id"`
	Quantity        int                  `json:"quantity"`
	DeliveredCount  int                  `json:"delivered_count"`
	TotalPrice      float64              `json:"total_price"`
	Status          string               `json:"status"`
	ProductName     string               `json:"product_name"`
	QuotaType       string               `json:"quota_type"`
	WarrantyHours   int                  `json:"warranty_hours"`
	Deliveries      []KiroShopDelivery   `json:"deliveries"`
}

// KiroShopDelivery represents a delivery batch.
type KiroShopDelivery struct {
	ID         int   `json:"id"`
	OrderID    int   `json:"order_id"`
	AccountIDs []int `json:"account_ids"`
}

// KiroShopBatchReplaceRequest is the batch-replace request body.
type KiroShopBatchReplaceRequest struct {
	DeliveryID int `json:"delivery_id"`
}

// KiroShopErrorResponse represents an API error response.
type KiroShopErrorResponse struct {
	Detail string `json:"detail"`
}

// KiroShopCheckBanResponse is the check-ban response.
type KiroShopCheckBanResponse struct {
	Success bool                   `json:"success"`
	Results []KiroShopBanResult    `json:"results"`
}

// KiroShopBanResult represents the ban status of a single account.
type KiroShopBanResult struct {
	Email           string `json:"email"`
	Status          string `json:"status"`
	StatusCode      int    `json:"status_code"`
	Banned          bool   `json:"banned"`
	Detail          string `json:"detail"`
	AccountID       int    `json:"account_id"`
	SubscriptionURL string `json:"subscription_url"`
}

// --- Client ---

// KiroShopClient is the HTTP client for the KiroShop API.
type KiroShopClient struct {
	baseURL     string
	httpClient  *http.Client
	token       string
	tokenExpiry int64
	email       string
	password    string
}

// NewKiroShopClient creates a new KiroShop API client.
func NewKiroShopClient(email, password string) *KiroShopClient {
	return &KiroShopClient{
		baseURL: kiroshopBaseURL,
		httpClient: &http.Client{
			Timeout: kiroshopRequestTimeout,
		},
		email:    email,
		password: password,
	}
}

// Login authenticates with the KiroShop API and stores the JWT token.
func (c *KiroShopClient) Login() error {
	body := KiroShopLoginRequest{
		Email:    c.email,
		Password: c.password,
	}
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshalling login request: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL+"/shop/api/auth/login", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("creating login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", kiroshopUserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading login response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var loginResp KiroShopLoginResponse
	if err := json.Unmarshal(respBody, &loginResp); err != nil {
		return fmt.Errorf("parsing login response: %w", err)
	}

	if !loginResp.Success {
		return fmt.Errorf("login unsuccessful: %s", string(respBody))
	}

	c.token = loginResp.Token

	// Extract expiry from JWT claims (base64-decode middle segment)
	exp, err := extractJWTExpiry(loginResp.Token)
	if err != nil {
		// Non-fatal: use a default expiry of 3 days
		c.tokenExpiry = time.Now().Add(72 * time.Hour).Unix()
	} else {
		c.tokenExpiry = exp
	}

	return nil
}

// extractJWTExpiry decodes the JWT payload and extracts the "exp" claim.
func extractJWTExpiry(token string) (int64, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid JWT format")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, fmt.Errorf("decoding JWT payload: %w", err)
	}

	var claims struct {
		Exp json.Number `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return 0, fmt.Errorf("parsing JWT claims: %w", err)
	}

	exp, err := claims.Exp.Int64()
	if err != nil {
		return 0, fmt.Errorf("parsing exp claim: %w", err)
	}

	return exp, nil
}

// doRequest executes an authenticated HTTP request.
func (c *KiroShopClient) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("creating request for %s: %w", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", kiroshopUserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", path, err)
	}
	return resp, nil
}

// GetProducts fetches all products from the KiroShop API.
func (c *KiroShopClient) GetProducts() ([]KiroShopProduct, error) {
	resp, err := c.doRequest("GET", "/shop/api/products", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading products response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get products failed (status %d): %s", resp.StatusCode, string(data))
	}

	var products []KiroShopProduct
	if err := json.Unmarshal(data, &products); err != nil {
		return nil, fmt.Errorf("parsing products response: %w", err)
	}

	return products, nil
}

// GetOrder fetches order details including deliveries.
func (c *KiroShopClient) GetOrder(orderID int) (*KiroShopOrder, error) {
	path := fmt.Sprintf("/shop/api/orders/%d", orderID)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading order response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get order %d failed (status %d): %s", orderID, resp.StatusCode, string(data))
	}

	var order KiroShopOrder
	if err := json.Unmarshal(data, &order); err != nil {
		return nil, fmt.Errorf("parsing order response: %w", err)
	}

	return &order, nil
}

// IsTokenExpiringSoon returns true if the JWT token will expire within the buffer period.
func (c *KiroShopClient) IsTokenExpiringSoon() bool {
	return time.Now().Unix() > c.tokenExpiry-kiroshopTokenBuffer
}

// BatchReplaceBanned calls the batch-replace-banned API for a delivery.
// Returns (success, detail_message, error).
func (c *KiroShopClient) BatchReplaceBanned(orderID, deliveryID int) (bool, string, error) {
	reqBody := KiroShopBatchReplaceRequest{DeliveryID: deliveryID}
	data, err := json.Marshal(reqBody)
	if err != nil {
		return false, "", fmt.Errorf("marshalling replace request: %w", err)
	}

	path := fmt.Sprintf("/shop/api/orders/%d/batch-replace-banned", orderID)
	resp, err := c.doRequest("POST", path, bytes.NewReader(data))
	if err != nil {
		return false, "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, "", fmt.Errorf("reading replace response: %w", err)
	}

	if resp.StatusCode == http.StatusOK {
		return true, string(respBody), nil
	}

	var errResp KiroShopErrorResponse
	if err := json.Unmarshal(respBody, &errResp); err != nil {
		return false, string(respBody), nil
	}
	return false, errResp.Detail, nil
}

// CheckBan checks ban status for accounts in a delivery.
func (c *KiroShopClient) CheckBan(orderID, deliveryID int) (*KiroShopCheckBanResponse, error) {
	reqBody := KiroShopBatchReplaceRequest{DeliveryID: deliveryID}
	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshalling check-ban request: %w", err)
	}

	path := fmt.Sprintf("/shop/api/orders/%d/check-ban", orderID)
	resp, err := c.doRequest("POST", path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading check-ban response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("check-ban failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result KiroShopCheckBanResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parsing check-ban response: %w", err)
	}

	return &result, nil
}

// --- Utility functions ---

// ResolveKiroShopCredentials resolves email and password from flags, env vars, or interactive prompt.
func ResolveKiroShopCredentials(flagEmail, flagPassword string) (string, string, error) {
	email := flagEmail
	if email == "" {
		email = os.Getenv("KIROSHOP_EMAIL")
	}
	if email == "" {
		fmt.Fprint(os.Stderr, "KiroShop Email: ")
		var input string
		if _, err := fmt.Scanln(&input); err != nil {
			return "", "", fmt.Errorf("reading email input: %w", err)
		}
		email = strings.TrimSpace(input)
	}
	if email == "" {
		return "", "", fmt.Errorf("email is required (use --email, KIROSHOP_EMAIL env var, or enter interactively)")
	}

	password := flagPassword
	if password == "" {
		password = os.Getenv("KIROSHOP_PASSWORD")
	}
	if password == "" {
		fmt.Fprint(os.Stderr, "KiroShop Password: ")
		if term.IsTerminal(int(os.Stdin.Fd())) {
			pwBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				return "", "", fmt.Errorf("reading password: %w", err)
			}
			fmt.Fprintln(os.Stderr) // newline after masked input
			password = string(pwBytes)
		} else {
			return "", "", fmt.Errorf("password is required (use --password, KIROSHOP_PASSWORD env var, or run in a terminal)")
		}
	}
	if password == "" {
		return "", "", fmt.Errorf("password is required (use --password, KIROSHOP_PASSWORD env var, or enter interactively)")
	}

	return email, password, nil
}

// FindProductStock finds a product by ID and returns its stock count.
// Returns -1 if the product is not found.
func FindProductStock(products []KiroShopProduct, productID int) int {
	for _, p := range products {
		if p.ID == productID {
			return p.Stock
		}
	}
	return -1
}

// PrintBanCheckResults formats and prints ban check results.
func PrintBanCheckResults(results []KiroShopBanResult) {
	bannedCount := 0
	for _, r := range results {
		if r.Banned {
			bannedCount++
		}
	}
	fmt.Fprintf(os.Stderr, "Ban check: %d/%d accounts banned\n", bannedCount, len(results))
	for _, r := range results {
		status := "OK"
		if r.Banned {
			status = "BANNED"
		}
		fmt.Fprintf(os.Stderr, "  %-30s %s (id: %d)\n", r.Email, status, r.AccountID)
	}
}

// FormatProductsStock returns a summary string of all product stock levels.
func FormatProductsStock(products []KiroShopProduct) string {
	parts := make([]string, 0, len(products))
	for _, p := range products {
		parts = append(parts, fmt.Sprintf("%d=%d", p.ID, p.Stock))
	}
	return strings.Join(parts, ", ")
}

// RunKiroShopPollingLoop polls for stock and triggers replacement when available.
func RunKiroShopPollingLoop(ctx context.Context, client *KiroShopClient, orderID, deliveryID, productID int, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	startTime := time.Now()
	pollCount := 0

	// Do an immediate first poll
	if err := doKiroShopPollCycle(client, orderID, deliveryID, productID, &pollCount, startTime); err != nil {
		if err == errKiroShopReplaceSuccess {
			return nil
		}
		// Log non-fatal poll errors and continue
		fmt.Fprintf(os.Stderr, "[%s] Poll error: %v\n", time.Now().Format("2006-01-02 15:04:05"), err)
	}

	for {
		select {
		case <-ctx.Done():
			elapsed := time.Since(startTime).Truncate(time.Second)
			fmt.Fprintf(os.Stderr, "[%s] Interrupted. Summary: %d polls over %s\n",
				time.Now().Format("2006-01-02 15:04:05"), pollCount, elapsed)
			return nil
		case <-ticker.C:
			// Re-authenticate if token is expiring soon
			if client.IsTokenExpiringSoon() {
				fmt.Fprintf(os.Stderr, "[%s] Token expiring, re-authenticating...\n",
					time.Now().Format("2006-01-02 15:04:05"))
				if err := client.Login(); err != nil {
					fmt.Fprintf(os.Stderr, "[%s] Re-auth failed: %v\n",
						time.Now().Format("2006-01-02 15:04:05"), err)
					continue
				}
				fmt.Fprintf(os.Stderr, "[%s] Re-authenticated successfully\n",
					time.Now().Format("2006-01-02 15:04:05"))
			}

			if err := doKiroShopPollCycle(client, orderID, deliveryID, productID, &pollCount, startTime); err != nil {
				if err == errKiroShopReplaceSuccess {
					return nil
				}
				fmt.Fprintf(os.Stderr, "[%s] Poll error: %v\n",
					time.Now().Format("2006-01-02 15:04:05"), err)
			}
		}
	}
}

// errKiroShopReplaceSuccess is a sentinel indicating successful replacement.
var errKiroShopReplaceSuccess = fmt.Errorf("replacement successful")

// doKiroShopPollCycle performs a single stock check and replacement attempt.
func doKiroShopPollCycle(client *KiroShopClient, orderID, deliveryID, productID int, pollCount *int, startTime time.Time) error {
	*pollCount++
	now := time.Now().Format("2006-01-02 15:04:05")

	products, err := client.GetProducts()
	if err != nil {
		return fmt.Errorf("fetching products: %w", err)
	}

	stock := FindProductStock(products, productID)
	allStocks := FormatProductsStock(products)

	if stock <= 0 {
		fmt.Fprintf(os.Stderr, "[%s] Poll #%d: product %d stock=%d (all products: %s)\n",
			now, *pollCount, productID, stock, allStocks)
		return nil
	}

	// Stock available — attempt replacement
	fmt.Fprintf(os.Stderr, "[%s] Poll #%d: product %d stock=%d — STOCK AVAILABLE!\n",
		now, *pollCount, productID, stock)
	fmt.Fprintf(os.Stderr, "[%s] Replacing banned accounts for delivery %d...\n", now, deliveryID)

	success, detail, err := client.BatchReplaceBanned(orderID, deliveryID)
	if err != nil {
		return fmt.Errorf("replacement request failed: %w", err)
	}

	if success {
		fmt.Fprintf(os.Stderr, "[%s] Replacement successful! %s\n", now, detail)
		return errKiroShopReplaceSuccess
	}

	// Replacement failed (e.g., insufficient stock due to race condition)
	fmt.Fprintf(os.Stderr, "[%s] Replacement failed: %s (will retry)\n", now, detail)
	return nil
}
