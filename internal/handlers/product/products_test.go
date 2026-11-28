package product

import (
	"context"
	"errors"
	productmocks "go-pet-shop/internal/handlers/product/mocks"
	"go-pet-shop/internal/models"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi"
	testifymock "github.com/stretchr/testify/mock"
)

func assertBodyContains(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	if !strings.Contains(w.Body.String(), want) {
		t.Fatalf("expected response body to contain %q, got %q", want, w.Body.String())
	}
}

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := productmocks.NewProducts(t)
	mock.On("GetAllProducts", testifymock.Anything).
		Return([]models.Product{{ID: 1, Name: "Dog Food"}}, nil).
		Once()

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	assertBodyContains(t, w, `"Name":"Dog Food"`)
}
func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := productmocks.NewProducts(t)
	mock.On("GetAllProducts", testifymock.Anything).
		Return([]models.Product(nil), errors.New("DB error")).
		Once()

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	assertBodyContains(t, w, "Failed to retrieve products")
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {
	// TODO: Написать Unit-тест для создания продукта (200 OK)
	mock := productmocks.NewProducts(t)
	mock.On("CreateProduct", testifymock.Anything, testifymock.MatchedBy(func(p models.Product) bool {
		return p.Name == "Dog Food" && p.Price == 20 && p.Stock == 5
	})).
		Return(1, nil).
		Once()

	// Создаем HTTP-запрос POST /products
	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод CreateProduct, который является http.HandlerFunc
	handler.CreateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	assertBodyContains(t, w, `"status":"Product created successfully"`)
	assertBodyContains(t, w, `"id":1`)
}

func TestCreateProduct_BadRequest(t *testing.T) {
	// TODO: Написать Unit-тест для создания продукта с невалидным JSON (400 Bad Request)
	mock := productmocks.NewProducts(t)

	// Создаем HTTP-запрос POST /products
	body := `{"Name":Dog Food", "Price":20, "Stock":-1}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод CreateProduct, который является http.HandlerFunc
	handler.CreateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	assertBodyContains(t, w, `"error":"Bad request"`)
}

func TestCreateProduct_Fail(t *testing.T) {
	// TODO: Написать Unit-тест для создания продукта при ошибке сервиса (500 Internal Server Error)
	mock := productmocks.NewProducts(t)
	mock.On("CreateProduct", testifymock.Anything, testifymock.Anything).
		Return(1, errors.New("DB error")).
		Once()

	// Создаем HTTP-запрос POST /products
	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод CreateProduct, который является http.HandlerFunc
	handler.CreateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	assertBodyContains(t, w, "Failed to create product")
}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	// TODO: Написать Unit-тест для обновления продукта (200 OK)
	mock := productmocks.NewProducts(t)
	mock.On("UpdateProduct", testifymock.Anything, testifymock.Anything).
		Return(nil).
		Once()

	// Создаем HTTP-запрос PUT /products

	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод UpdateteProduct, который является http.HandlerFunc
	handler.UpdateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	assertBodyContains(t, w, `"status":"Product updated successfully"`)
	assertBodyContains(t, w, `"id":1`)
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	// TODO: Написать Unit-тест для обновления продукта с невалидным JSON (400 Bad Request)
	mock := productmocks.NewProducts(t)

	// Создаем HTTP-запрос PUT /products

	body := `{"Name":"Dog Food, "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод UpdateProduct, который является http.HandlerFunc
	handler.UpdateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	assertBodyContains(t, w, `"message":"Invalid JSON payload"`)
}

func TestUpdateProduct_Fail(t *testing.T) {
	// TODO: Написать Unit-тест для обновления продукта при ошибке сервиса (500 Internal Server Error)
	mock := productmocks.NewProducts(t)
	mock.On("UpdateProduct", testifymock.Anything, testifymock.Anything).
		Return(errors.New("BD error")).
		Once()

	// Создаем HTTP-запрос PUT /products

	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод UpdateProduct, который является http.HandlerFunc
	handler.UpdateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	assertBodyContains(t, w, "Failed to update product")
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	// TODO: Написать Unit-тест для удаления продукта (200 OK)
	mock := productmocks.NewProducts(t)
	mock.On("DeleteProduct", testifymock.Anything, 1).
		Return(nil).
		Once()

	// Создаем HTTP-запрос Delete /products
	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод DeleteProduct, который является http.HandlerFunc
	handler.DeleteProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	assertBodyContains(t, w, `"status":"Product deleted successfully"`)
	assertBodyContains(t, w, `"id":1`)
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	// TODO: Написать Unit-тест для удаления продукта с пустым id (400 Bad Request)
	mock := productmocks.NewProducts(t)

	// Создаем HTTP-запрос Delete /products
	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод DeleteProduct, который является http.HandlerFunc
	handler.DeleteProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	assertBodyContains(t, w, `"message":"Product ID is required"`)
}

func TestDeleteProduct_Fail(t *testing.T) {
	// TODO: Написать Unit-тест для удаления продукта при ошибке сервиса (500 Internal Server Error)
	mock := productmocks.NewProducts(t)
	mock.On("DeleteProduct", testifymock.Anything, 1).
		Return(errors.New("DB error")).
		Once()

	// Создаем HTTP-запрос Delete /products
	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод DeleteProduct, который является http.HandlerFunc
	handler.DeleteProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	assertBodyContains(t, w, "Failed to delete product")
}
