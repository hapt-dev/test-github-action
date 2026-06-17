package rest

import (
	"encoding/json"
	"net/http"

	domainorder "github.com/phamtuanha21092003/golang-to-ser/internal/domain/order"
	usecaseorder "github.com/phamtuanha21092003/golang-to-ser/internal/usecase/order"
)

type OrderHandler struct {
	orders usecaseorder.UseCase
}

func NewOrderHandler(orders usecaseorder.UseCase) *OrderHandler {
	return &OrderHandler{orders: orders}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	items := make([]usecaseorder.CreateOrderItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, usecaseorder.CreateOrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	o, err := h.orders.CreateOrder(r.Context(), usecaseorder.CreateOrderInput{
		UserID: req.UserID,
		Items:  items,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toOrderResponse(o))
}

func toOrderResponse(o *domainorder.Order) orderResponse {
	items := make([]orderItemResponse, 0, len(o.Items))
	for _, item := range o.Items {
		items = append(items, orderItemResponse{
			ProductID:   item.ProductID,
			ProductName: item.ProductName,
			Price:       item.Price,
			Quantity:    item.Quantity,
		})
	}

	return orderResponse{
		ID:          o.ID,
		UserID:      o.UserID,
		Status:      string(o.Status),
		TotalAmount: o.TotalAmount,
		Items:       items,
	}
}
