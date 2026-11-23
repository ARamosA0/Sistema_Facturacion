package identity

import "github.com/go-chi/chi/v5"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts the identity endpoints on the /v1 router.
func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(withMeta)
		r.Post("/auth/sign-in", h.signIn)

		r.Group(func(r chi.Router) {
			r.Use(h.authenticate)
			r.Post("/auth/sign-out", h.signOut)
			r.Get("/me", h.me)
			r.With(Require(RoleAdmin)).Get("/organizations", h.listOrganizations)
			r.With(Require(RoleAdmin)).Post("/organizations", h.createOrganization)

			r.Route("/organizations/{orgID}", func(r chi.Router) {
				r.Use(h.organizationAccess)
				r.Get("/", h.getOrganization)
				r.With(Require(RoleAdmin, RoleOwner)).Get("/points-of-sale", h.listPointsOfSale)
				r.With(Require(RoleAdmin, RoleOwner)).Post("/points-of-sale", h.createPointOfSale)
				r.Get("/points-of-sale/{posID}", h.getPointOfSale)
				r.With(Require(RoleAdmin, RoleOwner)).Post("/workers", h.createWorker)
			})
		})
	})
}
