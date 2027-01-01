package product

import "coderstore/internal/httpx"

const (
	CodeInvalidProductType httpx.ErrorCode = "INVALID_PRODUCT_TYPE"
	CodeInvalidProductID   httpx.ErrorCode = "INVALID_PRODUCT_ID"
	CodeProductNotFound    httpx.ErrorCode = "PRODUCT_NOT_FOUND"
)
