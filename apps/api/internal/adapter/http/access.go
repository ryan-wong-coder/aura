package httpadapter

import (
	"context"
	"errors"

	"aura.local/aura/apps/api/internal/core/access"

	"github.com/gofiber/fiber/v3"
)

// AccessService is the permission use-case surface used by HTTP routes.
type AccessService interface {
	BootstrapSchema(ctx context.Context) error
	Grant(ctx context.Context, relationships []access.Relationship) error
	Revoke(ctx context.Context, relationships []access.Relationship) error
	Check(ctx context.Context, request access.CheckRequest) (access.Decision, error)
}

type accessHandler struct {
	access AccessService
}

func registerAccessRoutes(v1 fiber.Router, service AccessService) {
	if service == nil {
		return
	}
	h := accessHandler{access: service}
	group := v1.Group("/access")
	group.Post("/schema/bootstrap", h.bootstrapSchema)
	group.Post("/relationships/grant", h.grant)
	group.Post("/relationships/revoke", h.revoke)
	group.Post("/check", h.check)
}

func (h accessHandler) bootstrapSchema(c fiber.Ctx) error {
	if err := h.access.BootstrapSchema(c.Context()); err != nil {
		return accessError(err)
	}
	return c.JSON(fiber.Map{"status": "schema_written"})
}

type relationshipBody struct {
	Relationships []access.Relationship `json:"relationships"`
}

func (h accessHandler) grant(c fiber.Ctx) error {
	var body relationshipBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	if err := h.access.Grant(c.Context(), body.Relationships); err != nil {
		return accessError(err)
	}
	return c.JSON(fiber.Map{"status": "granted"})
}

func (h accessHandler) revoke(c fiber.Ctx) error {
	var body relationshipBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	if err := h.access.Revoke(c.Context(), body.Relationships); err != nil {
		return accessError(err)
	}
	return c.JSON(fiber.Map{"status": "revoked"})
}

func (h accessHandler) check(c fiber.Ctx) error {
	var body access.CheckRequest
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	decision, err := h.access.Check(c.Context(), body)
	if err != nil {
		return accessError(err)
	}
	return c.JSON(fiber.Map{"decision": decision})
}

func accessError(err error) error {
	status := fiber.StatusInternalServerError
	switch {
	case errors.Is(err, access.ErrInvalidReference):
		status = fiber.StatusUnprocessableEntity
	case errors.Is(err, access.ErrStoreUnavailable):
		status = fiber.StatusServiceUnavailable
	}
	return fiber.NewError(status, access.ErrorCode(err))
}
