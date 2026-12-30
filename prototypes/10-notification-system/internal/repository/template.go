package repository

import "prototypes/10-notification-system/internal/domain"

// TemplateRepository looks up notification wording by name.
type TemplateRepository interface {
	Template(name string) (domain.Template, bool)
}

// StaticTemplates is a fixed, read-only set of templates.
type StaticTemplates map[string]domain.Template

func (t StaticTemplates) Template(name string) (domain.Template, bool) {
	v, ok := t[name]
	return v, ok
}

// DefaultTemplates returns the templates used by the demo and server.
func DefaultTemplates() StaticTemplates {
	return StaticTemplates{
		"order_shipped": {
			Title: "Your order is on the way", Body: "Hi {{name}}, order {{order}} has shipped.",
			Category: "orders", Channels: []domain.Channel{domain.IOSPush, domain.AndroidPush, domain.Email},
		},
		"login_code": {
			Title: "Your login code", Body: "{{code}} is your login code.",
			Category: "security", Channels: []domain.Channel{domain.SMS},
		},
		"sale": {
			Title: "{{percent}}% off today", Body: "{{name}}, the sale ends tonight.",
			Category: "marketing", Channels: domain.AllChannels,
		},
	}
}
