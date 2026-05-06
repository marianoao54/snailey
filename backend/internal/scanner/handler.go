package scanner

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
)

type Handler struct {
	queries  *db.Queries
	tokenSvc *auth.TokenService
}

func NewHandler(queries *db.Queries, tokenSvc *auth.TokenService) *Handler {
	return &Handler{queries: queries, tokenSvc: tokenSvc}
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Post("/scan", h.ScanQR)
}

type ScanPayload struct {
	QRToken string `json:"qr_token"`
}

type ScanResponse struct {
	Success      bool             `json:"success"`
	Message      string           `json:"message"`
	Customer     db.Customer      `json:"customer,omitempty"`
	BenefitClaim *db.BenefitClaim `json:"benefit_claim,omitempty"`
}

func (h *Handler) ScanQR(w http.ResponseWriter, r *http.Request) {
	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	var payload ScanPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	// 1. Validate the JWT QR token
	qrClaims, err := h.tokenSvc.ValidateQRToken(payload.QRToken)
	if err != nil {
		httperr.RespondJSON(w, http.StatusOK, ScanResponse{Success: false, Message: "Código QR Inválido o Expirado"})
		return
	}

	customerID, err := uuid.Parse(qrClaims.Subject)
	if err != nil {
		httperr.RespondJSON(w, http.StatusOK, ScanResponse{Success: false, Message: "Código QR Malformado"})
		return
	}

	// 2. Fetch customer
	customer, err := h.queries.GetCustomerByID(r.Context(), customerID)
	if err != nil {
		httperr.RespondJSON(w, http.StatusOK, ScanResponse{Success: false, Message: "Cliente no encontrado"})
		return
	}

	// 3. (Optional) Check benefits or tier restrictions.
	// For M3 MVP, any valid QR just gets registered as a generic scan.
	claimID, _ := uuid.NewV7()
	adminUUID := uuid.NullUUID{UUID: *adminClaims.AdminID, Valid: true}

	claim, err := h.queries.CreateBenefitClaim(r.Context(), db.CreateBenefitClaimParams{
		ID:               claimID,
		CustomerID:       customerID,
		BenefitType:      "generic_scan", // In M4 we can read this from event or QR payload
		ReferenceID:      uuid.NullUUID{},
		ScannedByAdminID: adminUUID.UUID, // Note: the query uses UUID directly, not NullUUID based on schema
	})

	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Error registering scan", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, ScanResponse{
		Success:      true,
		Message:      "Código escaneado correctamente",
		Customer:     customer,
		BenefitClaim: &claim,
	})
}
