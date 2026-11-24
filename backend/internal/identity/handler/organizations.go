package handler

import (
	"net/http"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

func (h *Handler) listOrganizations(w http.ResponseWriter, r *http.Request) {
	p, _ := contracts.PrincipalFrom(r.Context())
	orgs, err := h.svc.ListOrganizations(r.Context(), p)
	h.respond(w, r, http.StatusOK, orgs, err)
}

func (h *Handler) createOrganization(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LegalName string  `json:"legal_name"`
		TaxID     *string `json:"tax_id"`
		Owner     struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		} `json:"owner"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	org, owner, err := h.svc.CreateOrganization(r.Context(), p, model.CreateOrganizationInput{
		LegalName: body.LegalName, TaxID: body.TaxID, OwnerEmail: body.Owner.Email, OwnerPassword: body.Owner.Password,
	})
	h.respond(w, r, http.StatusCreated, map[string]any{"organization": org, "owner": owner}, err)
}

func (h *Handler) getOrganization(w http.ResponseWriter, r *http.Request) {
	p, _ := contracts.PrincipalFrom(r.Context())
	org, err := h.svc.GetOrganization(r.Context(), p, orgParam(r))
	h.respond(w, r, http.StatusOK, org, err)
}

func (h *Handler) updateOrganization(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LegalName     *string `json:"legal_name"`
		TaxID         *string `json:"tax_id"`
		TradeName     *string `json:"trade_name"`
		FiscalAddress *string `json:"fiscal_address"`
		Department    *string `json:"department"`
		Province      *string `json:"province"`
		District      *string `json:"district"`
		Ubigeo        *string `json:"ubigeo"`
		Phone         *string `json:"phone"`
		ContactEmail  *string `json:"contact_email"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	org, err := h.svc.UpdateOrganization(r.Context(), p, orgParam(r), model.OrganizationProfileInput(body))
	h.respond(w, r, http.StatusOK, org, err)
}
