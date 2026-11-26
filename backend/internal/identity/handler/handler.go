// Package handler exposes the identity use cases over HTTP.
package handler

import (
	"github.com/go-chi/chi/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/service"
)

type Handler struct {
	svc       *service.Service
	orgRoutes []func(chi.Router)
	// PlatformRoutes are other modules' routes under /v1 behind the session
	// (the admin's subscription plans); each authorizes in its service.
	PlatformRoutes []func(chi.Router)
}

// New builds the identity handler. orgRoutes are other modules' routes, mounted
// under /organizations/{orgID} behind the session and the tenant check.
func New(svc *service.Service, orgRoutes ...func(chi.Router)) *Handler {
	return &Handler{svc: svc, orgRoutes: orgRoutes}
}

// Routes mounts the identity endpoints on the /v1 router.
func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(withMeta)
		r.Post("/auth/sign-in", h.signIn)

		r.Group(func(r chi.Router) {
			r.Use(h.authenticate)
			r.Post("/auth/sign-out", h.signOut)
			r.Post("/auth/reauthenticate", h.reauthenticate)
			r.Get("/me", h.me)
			r.With(Require(model.RoleAdmin)).Get("/organizations", h.listOrganizations)
			r.With(Require(model.RoleAdmin)).Post("/organizations", h.createOrganization)
			for _, mount := range h.PlatformRoutes {
				mount(r)
			}

			r.Route("/organizations/{orgID}", func(r chi.Router) {
				r.Use(h.organizationAccess)
				r.Get("/", h.getOrganization)
				r.With(Require(model.RoleAdmin, model.RoleOwner)).Get("/points-of-sale", h.listPointsOfSale)
				r.With(Require(model.RoleAdmin, model.RoleOwner)).Post("/points-of-sale", h.createPointOfSale)
				r.Get("/points-of-sale/{posID}", h.getPointOfSale)
				r.With(Require(model.RoleAdmin, model.RoleOwner)).Patch("/", h.updateOrganization)
				r.With(Require(model.RoleAdmin, model.RoleOwner)).Post("/workers", h.createWorker)
				r.With(Require(model.RoleAdmin)).Post("/owners", h.createOwner)
				r.Group(func(r chi.Router) {
					r.Use(Require(model.RoleAdmin, model.RoleOwner))
					r.Get("/users", h.listUsers)
					r.Get("/users/{userID}", h.getUser)
					r.Patch("/users/{userID}", h.updateUser)
					r.Post("/users/{userID}/deactivate", h.deactivateUser)
					r.Post("/users/{userID}/reactivate", h.reactivateUser)
				})
				for _, mount := range h.orgRoutes {
					mount(r)
				}
			})
		})
	})
}
