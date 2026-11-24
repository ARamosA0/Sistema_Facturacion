package service

import (
	"net/mail"
	"regexp"
	"strings"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
)

var (
	dniPattern    = regexp.MustCompile(`^[0-9]{8}$`)
	phonePattern  = regexp.MustCompile(`^\+?[0-9]{6,15}$`)
	ubigeoPattern = regexp.MustCompile(`^[0-9]{6}$`)
)

const maxTextLen = 200

// optional trims a text field (blank is nil) and, when pattern is set,
// requires the value to match it.
func optional(v *string, field string, pattern *regexp.Regexp) (*string, error) {
	if v == nil {
		return nil, nil
	}
	t := strings.TrimSpace(*v)
	switch {
	case t == "":
		return nil, nil
	case len([]rune(t)) > maxTextLen, pattern != nil && !pattern.MatchString(t):
		return nil, model.ValidationError{Field: field}
	}
	return &t, nil
}

func validateProfile(in model.Profile) (model.Profile, error) {
	var out model.Profile
	var err error
	for _, f := range []struct {
		dst     **string
		src     *string
		field   string
		pattern *regexp.Regexp
	}{
		{&out.FirstName, in.FirstName, "first_name", nil},
		{&out.LastName, in.LastName, "last_name", nil},
		{&out.DNI, in.DNI, "dni", dniPattern},
		{&out.Phone, in.Phone, "phone", phonePattern},
	} {
		if *f.dst, err = optional(f.src, f.field, f.pattern); err != nil {
			return model.Profile{}, err
		}
	}
	return out, nil
}

// optionalEmail trims and validates a contact email; blank is nil.
func optionalEmail(v *string, field string) (*string, error) {
	t, err := optional(v, field, nil)
	if t == nil || err != nil {
		return t, err
	}
	if a, err := mail.ParseAddress(*t); err != nil || a.Address != *t {
		return nil, model.ValidationError{Field: field}
	}
	return t, nil
}
