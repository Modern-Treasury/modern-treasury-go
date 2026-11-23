// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package moderntreasury

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Modern-Treasury/modern-treasury-go/v2/internal/apijson"
	"github.com/Modern-Treasury/modern-treasury-go/v2/internal/apiquery"
	"github.com/Modern-Treasury/modern-treasury-go/v2/internal/param"
	"github.com/Modern-Treasury/modern-treasury-go/v2/internal/requestconfig"
	"github.com/Modern-Treasury/modern-treasury-go/v2/option"
	"github.com/Modern-Treasury/modern-treasury-go/v2/packages/pagination"
	"github.com/Modern-Treasury/modern-treasury-go/v2/shared"
)

// PaymentRequestService contains methods and other services that help with
// interacting with the Modern Treasury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPaymentRequestService] method instead.
type PaymentRequestService struct {
	Options []option.RequestOption
}

// NewPaymentRequestService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPaymentRequestService(opts ...option.RequestOption) (r *PaymentRequestService) {
	r = &PaymentRequestService{}
	r.Options = opts
	return
}

// Gets an incoming drawdown request.
func (r *PaymentRequestService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *PaymentRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/payment_requests/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Approves or declines a pending drawdown request.
func (r *PaymentRequestService) Update(ctx context.Context, id string, body PaymentRequestUpdateParams, opts ...option.RequestOption) (res *PaymentRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/payment_requests/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Lists incoming drawdown requests.
func (r *PaymentRequestService) List(ctx context.Context, query PaymentRequestListParams, opts ...option.RequestOption) (res *pagination.Page[PaymentRequest], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "api/payment_requests"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Lists incoming drawdown requests.
func (r *PaymentRequestService) ListAutoPaging(ctx context.Context, query PaymentRequestListParams, opts ...option.RequestOption) *pagination.PageAutoPager[PaymentRequest] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Simulates cancellation of a pending wire drawdown request in sandbox.
func (r *PaymentRequestService) CancelSimulation(ctx context.Context, id string, body PaymentRequestCancelSimulationParams, opts ...option.RequestOption) (res *PaymentRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/simulations/payment_requests/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Simulates receiving a wire drawdown request in sandbox.
func (r *PaymentRequestService) Simulate(ctx context.Context, body PaymentRequestSimulateParams, opts ...option.RequestOption) (res *PaymentRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "api/simulations/payment_requests"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type PaymentRequest struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Value in specified currency's smallest unit. e.g. $10 would be represented
	// as 1000.
	Amount    int64     `json:"amount" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Three-letter ISO currency code.
	Currency          shared.Currency `json:"currency" api:"required"`
	Description       string          `json:"description" api:"required,nullable"`
	InternalAccountID string          `json:"internal_account_id" api:"required" format:"uuid"`
	// This field will be true if this object exists in the live environment or false
	// if it exists in the test environment.
	LiveMode                bool                      `json:"live_mode" api:"required"`
	Object                  string                    `json:"object" api:"required"`
	PaymentType             PaymentRequestPaymentType `json:"payment_type" api:"required"`
	RequestingPartyName     string                    `json:"requesting_party_name" api:"required"`
	RequestingRoutingNumber string                    `json:"requesting_routing_number" api:"required"`
	Status                  PaymentRequestStatus      `json:"status" api:"required"`
	UpdatedAt               time.Time                 `json:"updated_at" api:"required" format:"date-time"`
	JSON                    paymentRequestJSON        `json:"-"`
}

// paymentRequestJSON contains the JSON metadata for the struct [PaymentRequest]
type paymentRequestJSON struct {
	ID                      apijson.Field
	Amount                  apijson.Field
	CreatedAt               apijson.Field
	Currency                apijson.Field
	Description             apijson.Field
	InternalAccountID       apijson.Field
	LiveMode                apijson.Field
	Object                  apijson.Field
	PaymentType             apijson.Field
	RequestingPartyName     apijson.Field
	RequestingRoutingNumber apijson.Field
	Status                  apijson.Field
	UpdatedAt               apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *PaymentRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentRequestJSON) RawJSON() string {
	return r.raw
}

type PaymentRequestPaymentType string

const (
	PaymentRequestPaymentTypeWire PaymentRequestPaymentType = "wire"
	PaymentRequestPaymentTypeRtp  PaymentRequestPaymentType = "rtp"
)

func (r PaymentRequestPaymentType) IsKnown() bool {
	switch r {
	case PaymentRequestPaymentTypeWire, PaymentRequestPaymentTypeRtp:
		return true
	}
	return false
}

type PaymentRequestStatus string

const (
	PaymentRequestStatusApproved  PaymentRequestStatus = "approved"
	PaymentRequestStatusCancelled PaymentRequestStatus = "cancelled"
	PaymentRequestStatusDeclined  PaymentRequestStatus = "declined"
	PaymentRequestStatusPending   PaymentRequestStatus = "pending"
)

func (r PaymentRequestStatus) IsKnown() bool {
	switch r {
	case PaymentRequestStatusApproved, PaymentRequestStatusCancelled, PaymentRequestStatusDeclined, PaymentRequestStatusPending:
		return true
	}
	return false
}

type PaymentRequestUpdateParams struct {
	// Approve the request and create a payment order, or decline the request.
	Status param.Field[PaymentRequestUpdateParamsStatus] `json:"status" api:"required"`
}

func (r PaymentRequestUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Approve the request and create a payment order, or decline the request.
type PaymentRequestUpdateParamsStatus string

const (
	PaymentRequestUpdateParamsStatusApproved PaymentRequestUpdateParamsStatus = "approved"
	PaymentRequestUpdateParamsStatusDeclined PaymentRequestUpdateParamsStatus = "declined"
)

func (r PaymentRequestUpdateParamsStatus) IsKnown() bool {
	switch r {
	case PaymentRequestUpdateParamsStatusApproved, PaymentRequestUpdateParamsStatusDeclined:
		return true
	}
	return false
}

type PaymentRequestListParams struct {
	ID                param.Field[string]                              `query:"id"`
	AfterCursor       param.Field[string]                              `query:"after_cursor"`
	CreatedAtEnd      param.Field[time.Time]                           `query:"created_at_end" format:"date-time"`
	CreatedAtStart    param.Field[time.Time]                           `query:"created_at_start" format:"date-time"`
	InternalAccountID param.Field[string]                              `query:"internal_account_id"`
	PaymentType       param.Field[PaymentRequestListParamsPaymentType] `query:"payment_type"`
	PerPage           param.Field[int64]                               `query:"per_page"`
	Status            param.Field[PaymentRequestListParamsStatus]      `query:"status"`
}

// URLQuery serializes [PaymentRequestListParams]'s query parameters as
// `url.Values`.
func (r PaymentRequestListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type PaymentRequestListParamsPaymentType string

const (
	PaymentRequestListParamsPaymentTypeWire PaymentRequestListParamsPaymentType = "wire"
	PaymentRequestListParamsPaymentTypeRtp  PaymentRequestListParamsPaymentType = "rtp"
)

func (r PaymentRequestListParamsPaymentType) IsKnown() bool {
	switch r {
	case PaymentRequestListParamsPaymentTypeWire, PaymentRequestListParamsPaymentTypeRtp:
		return true
	}
	return false
}

type PaymentRequestListParamsStatus string

const (
	PaymentRequestListParamsStatusApproved  PaymentRequestListParamsStatus = "approved"
	PaymentRequestListParamsStatusCancelled PaymentRequestListParamsStatus = "cancelled"
	PaymentRequestListParamsStatusDeclined  PaymentRequestListParamsStatus = "declined"
	PaymentRequestListParamsStatusPending   PaymentRequestListParamsStatus = "pending"
)

func (r PaymentRequestListParamsStatus) IsKnown() bool {
	switch r {
	case PaymentRequestListParamsStatusApproved, PaymentRequestListParamsStatusCancelled, PaymentRequestListParamsStatusDeclined, PaymentRequestListParamsStatusPending:
		return true
	}
	return false
}

type PaymentRequestCancelSimulationParams struct {
	Status param.Field[PaymentRequestCancelSimulationParamsStatus] `json:"status" api:"required"`
}

func (r PaymentRequestCancelSimulationParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentRequestCancelSimulationParamsStatus string

const (
	PaymentRequestCancelSimulationParamsStatusCancelled PaymentRequestCancelSimulationParamsStatus = "cancelled"
)

func (r PaymentRequestCancelSimulationParamsStatus) IsKnown() bool {
	switch r {
	case PaymentRequestCancelSimulationParamsStatusCancelled:
		return true
	}
	return false
}

type PaymentRequestSimulateParams struct {
	// Value in specified currency's smallest unit. e.g. $10 would be represented
	// as 1000.
	Amount                  param.Field[int64]  `json:"amount" api:"required"`
	InternalAccountID       param.Field[string] `json:"internal_account_id" api:"required" format:"uuid"`
	RequestingAccountNumber param.Field[string] `json:"requesting_account_number" api:"required"`
	RequestingPartyName     param.Field[string] `json:"requesting_party_name" api:"required"`
	RequestingRoutingNumber param.Field[string] `json:"requesting_routing_number" api:"required"`
	// An optional description for internal use.
	Description param.Field[string] `json:"description"`
}

func (r PaymentRequestSimulateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
