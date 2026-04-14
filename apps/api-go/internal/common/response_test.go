package common

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestSuccessNormalizesDecimalValues(t *testing.T) {
	resp := Success(PageResult{
		List: []any{
			map[string]any{
				"base_price": decimal.RequireFromString("12.34"),
				"nested": map[string]any{
					"subtotal": decimal.RequireFromString("56.78"),
				},
			},
		},
		Pagination: Pagination{Page: 1, PageSize: 20, Total: 1},
	})

	page, ok := resp.Data.(PageResult)
	if !ok {
		t.Fatalf("resp.Data type = %T, want PageResult", resp.Data)
	}

	list, ok := page.List.([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("page.List = %#v, want single item list", page.List)
	}

	item, ok := list[0].(map[string]any)
	if !ok {
		t.Fatalf("list[0] type = %T, want map[string]any", list[0])
	}

	if got, ok := item["base_price"].(float64); !ok || got != 12.34 {
		t.Fatalf("base_price = %#v, want float64(12.34)", item["base_price"])
	}

	nested, ok := item["nested"].(map[string]any)
	if !ok {
		t.Fatalf("nested type = %T, want map[string]any", item["nested"])
	}

	if got, ok := nested["subtotal"].(float64); !ok || got != 56.78 {
		t.Fatalf("subtotal = %#v, want float64(56.78)", nested["subtotal"])
	}
}

func TestErrorResponseNormalizesParams(t *testing.T) {
	resp := ErrorResponse(40001, "库存不足", map[string]any{
		"available": 3,
		"amount":    decimal.RequireFromString("99.90"),
	})

	if got, ok := resp.Params["amount"].(float64); !ok || got != 99.9 {
		t.Fatalf("amount = %#v, want float64(99.9)", resp.Params["amount"])
	}

	if got, ok := resp.Params["available"].(int); !ok || got != 3 {
		t.Fatalf("available = %#v, want int(3)", resp.Params["available"])
	}
}

func TestSuccessNormalizesUUIDValuesForGinJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	id := uuid.MustParse("561e303b-23bb-463b-a878-af3b47e8c629")
	router := gin.New()
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, Success(map[string]any{
			"id": id,
			"user": map[string]any{
				"id": &id,
			},
		}))
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	body := recorder.Body.String()
	if strings.Contains(body, "[86,30,48,59") {
		t.Fatalf("response body still contains uuid byte array: %s", body)
	}
	if !strings.Contains(body, `"id":"561e303b-23bb-463b-a878-af3b47e8c629"`) {
		t.Fatalf("response body missing uuid string: %s", body)
	}

	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
}
