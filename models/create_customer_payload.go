package models

import "encoding/json"

// CreateCustomerPayload identifies a customer and the contact details the API
// can reach them on. Only CustomerId is required: a caller may know a customer
// by an email address or phone number alone, with no name to give.
type CreateCustomerPayload struct {
	CustomerId            string `json:"customerId" validate:"required"`
	ExternalID            string `json:"externalId"`
	FirstName             string `json:"firstName"`
	LastName              string `json:"lastName"`
	Email                 string `json:"email"`
	PhoneNumber           string `json:"phoneNumber"`
	PushNotificationToken string `json:"pushNotificationToken"`
}

// MarshalJSON keeps existing callers working by defaulting externalId to
// customerId when it is not supplied explicitly.
func (p CreateCustomerPayload) MarshalJSON() ([]byte, error) {
	type payload CreateCustomerPayload
	resolved := payload(p)
	if resolved.ExternalID == "" {
		resolved.ExternalID = resolved.CustomerId
	}
	return json.Marshal(resolved)
}
