package warehouse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type OrderItem struct {
	SKU         string `json:"sku"`
	ProductName string `json:"product_name"`
	Qty         int    `json:"qty"`
}

type Order struct {
	OrderID   string      `json:"order_id"`
	Channel   string      `json:"channel"`
	Status    string      `json:"status"`
	CreatedAt string      `json:"created_at"`
	Items     []OrderItem `json:"items"`
}

type ordersResponse struct {
	Data struct {
		Orders   []Order `json:"orders"`
		Page     int     `json:"page"`
		PageSize int     `json:"page_size"`
		Total    int     `json:"total"`
	} `json:"data"`
}

type orderDetailResponse struct {
	Data Order `json:"data"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type SumberClient struct {
	baseURL    string
	httpClient *http.Client
}

type SumberAPIError struct {
	StatusCode int
	Message    string
}

func (e *SumberAPIError) Error() string {
	return e.Message
}

func NewSumberClient(baseURL string) *SumberClient {
	return &SumberClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *SumberClient) DaftarApproved() ([]Order, error) {
	const pageSize = 100

	var semua []Order
	total := 0

	for page := 1; ; page++ {
		endpoint, err := url.Parse(s.baseURL + "/orders")
		if err != nil {
			return nil, fmt.Errorf("URL sumber tidak valid: %w", err)
		}

		query := endpoint.Query()
		query.Set("status", "APPROVED")
		query.Set("page", fmt.Sprint(page))
		query.Set("page_size", fmt.Sprint(pageSize))
		endpoint.RawQuery = query.Encode()

		resp, err := s.httpClient.Get(endpoint.String())
		if err != nil {
			return nil, fmt.Errorf("memanggil sumber pesanan: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			err := decodeSumberError(resp)
			return nil, err
		}

		var hasil ordersResponse
		err = json.NewDecoder(resp.Body).Decode(&hasil)
		resp.Body.Close()

		if err != nil {
			return nil, fmt.Errorf("membaca respons sumber pesanan: %w", err)
		}

		if page == 1 {
			total = hasil.Data.Total
		}

		semua = append(semua, hasil.Data.Orders...)

		if len(semua) >= total {
			break
		}

		if len(hasil.Data.Orders) == 0 {
			return nil, fmt.Errorf(
				"pagination sumber tidak lengkap: menerima %d dari %d pesanan",
				len(semua), total,
			)
		}
	}

	return semua, nil
}

// DetailPesanan mengambil satu pesanan melalui endpoint HTTP Source Service.
func (s *SumberClient) DetailPesanan(orderID string) (Order, error) {
	endpoint := s.baseURL + "/orders/" + url.PathEscape(orderID)

	resp, err := s.httpClient.Get(endpoint)
	if err != nil {
		return Order{}, fmt.Errorf("menghubungi sumber pesanan: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Order{}, decodeSumberError(resp)
	}

	var hasil orderDetailResponse
	if err := json.NewDecoder(resp.Body).Decode(&hasil); err != nil {
		return Order{}, fmt.Errorf("membaca detail pesanan: %w", err)
	}

	return hasil.Data, nil
}

func decodeSumberError(resp *http.Response) error {
	defer resp.Body.Close()

	var apiError errorResponse
	_ = json.NewDecoder(resp.Body).Decode(&apiError)

	if apiError.Error == "" {
		apiError.Error = resp.Status
	}

	return &SumberAPIError{
		StatusCode: resp.StatusCode,
		Message:    apiError.Error,
	}
}
