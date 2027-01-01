package product

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"coderstore/internal/httpx"
)

const (
	defaultLimit      = 20
	maxLimit          = 100
	minTitleLen       = 3
	maxTitleLen       = 120
	maxDescriptionLen = 5000
	maxLocationLen    = 120
	maxImageURLs      = 10
)

var (
	ErrInvalidProductType = errors.New("product type must be 'physical' or 'digital'")
	ErrInvalidProductID   = errors.New("invalid product id")
	uuidRegex             = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	validConditions       = map[string]bool{
		"new":         true,
		"like_new":    true,
		"used":        true,
		"refurbished": true,
	}
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	if filter.ProductType != "" && filter.ProductType != "physical" && filter.ProductType != "digital" {
		return ListResult{}, ErrInvalidProductType
	}

	if filter.Limit <= 0 {
		filter.Limit = defaultLimit
	} else if filter.Limit > maxLimit {
		filter.Limit = maxLimit
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	products, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return ListResult{}, err
	}

	return ListResult{
		Products: products,
		Total:    total,
		Limit:    filter.Limit,
		Offset:   filter.Offset,
	}, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Product, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.ProductType = strings.TrimSpace(input.ProductType)

	titleLen := utf8.RuneCountInString(input.Title)
	if titleLen < minTitleLen || titleLen > maxTitleLen {
		return Product{}, &ValidationError{
			Code:    httpx.CodeInvalidRequest,
			Message: "title must be between 3 and 120 characters",
		}
	}

	descLen := utf8.RuneCountInString(input.Description)
	if descLen == 0 || descLen > maxDescriptionLen {
		return Product{}, &ValidationError{
			Code:    httpx.CodeInvalidRequest,
			Message: "description must be between 1 and 5000 characters",
		}
	}

	if input.ProductType != "physical" && input.ProductType != "digital" {
		return Product{}, &ValidationError{
			Code:    CodeInvalidProductType,
			Message: ErrInvalidProductType.Error(),
		}
	}

	if input.PricePaise == nil {
		return Product{}, &ValidationError{
			Code:    httpx.CodeInvalidRequest,
			Message: "price_paise is required",
		}
	}
	if *input.PricePaise < 0 {
		return Product{}, &ValidationError{
			Code:    httpx.CodeInvalidRequest,
			Message: "price_paise must be greater than or equal to 0",
		}
	}

	input.Condition = normalizeOptionalString(input.Condition)
	input.Location = normalizeOptionalString(input.Location)

	if input.ProductType == "digital" {
		if input.Condition != nil {
			return Product{}, &ValidationError{
				Code:    httpx.CodeInvalidRequest,
				Message: "condition is only allowed for physical products",
			}
		}
		if input.Location != nil {
			return Product{}, &ValidationError{
				Code:    httpx.CodeInvalidRequest,
				Message: "location is only allowed for physical products",
			}
		}
	} else {
		if input.Condition != nil && !validConditions[*input.Condition] {
			return Product{}, &ValidationError{
				Code:    httpx.CodeInvalidRequest,
				Message: "condition must be one of: new, like_new, used, refurbished",
			}
		}
		if input.Location != nil && utf8.RuneCountInString(*input.Location) > maxLocationLen {
			return Product{}, &ValidationError{
				Code:    httpx.CodeInvalidRequest,
				Message: "location must not exceed 120 characters",
			}
		}
	}

	if input.ImageURLs == nil {
		input.ImageURLs = []string{}
	}
	if len(input.ImageURLs) > maxImageURLs {
		return Product{}, &ValidationError{
			Code:    httpx.CodeInvalidRequest,
			Message: "image_urls must not contain more than 10 items",
		}
	}
	for i, rawURL := range input.ImageURLs {
		trimmed := strings.TrimSpace(rawURL)
		parsed, err := url.ParseRequestURI(trimmed)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return Product{}, &ValidationError{
				Code:    httpx.CodeInvalidRequest,
				Message: "each image_urls item must be a valid http or https URL",
			}
		}
		input.ImageURLs[i] = trimmed
	}

	// Temporary backend-generated seller ID until user auth provides it from context.
	sellerID := generateUUIDv4()
	return s.repo.Create(ctx, sellerID, input)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if !uuidRegex.MatchString(id) {
		return ErrInvalidProductID
	}

	return s.repo.Delete(ctx, id)
}

func normalizeOptionalString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func generateUUIDv4() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
