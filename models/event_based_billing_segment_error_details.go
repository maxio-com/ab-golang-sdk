// Package advancedbilling
// This file was automatically generated for Maxio by APIMATIC v3.0 ( https://www.apimatic.io ).
package models

import (
    "encoding/json"
    "fmt"
)

// EventBasedBillingSegmentErrorDetails represents a EventBasedBillingSegmentErrorDetails struct.
type EventBasedBillingSegmentErrorDetails struct {
    // The key of the object would be a number (an index in the request array) where the error occurred. In the value object, the key represents the field and the value is an array with error messages. In most cases, this object would contain just one key.
    Segments             map[string]interface{} `json:"segments,omitempty"`
    PricePoint           []string               `json:"price_point,omitempty"`
    AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for EventBasedBillingSegmentErrorDetails,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (e EventBasedBillingSegmentErrorDetails) String() string {
    return fmt.Sprintf(
    	"EventBasedBillingSegmentErrorDetails[Segments=%v, PricePoint=%v, AdditionalProperties=%v]",
    	e.Segments, e.PricePoint, e.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for EventBasedBillingSegmentErrorDetails.
// It customizes the JSON marshaling process for EventBasedBillingSegmentErrorDetails objects.
func (e EventBasedBillingSegmentErrorDetails) MarshalJSON() (
    []byte,
    error) {
    if err := DetectConflictingProperties(e.AdditionalProperties,
        "segments", "price_point"); err != nil {
        return []byte{}, err
    }
    return json.Marshal(e.toMap())
}

// toMap converts the EventBasedBillingSegmentErrorDetails object to a map representation for JSON marshaling.
func (e EventBasedBillingSegmentErrorDetails) toMap() map[string]any {
    structMap := make(map[string]any)
    MergeAdditionalProperties(structMap, e.AdditionalProperties)
    if e.Segments != nil {
        structMap["segments"] = e.Segments
    }
    if e.PricePoint != nil {
        structMap["price_point"] = e.PricePoint
    }
    return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for EventBasedBillingSegmentErrorDetails.
// It customizes the JSON unmarshaling process for EventBasedBillingSegmentErrorDetails objects.
func (e *EventBasedBillingSegmentErrorDetails) UnmarshalJSON(input []byte) error {
    var temp tempEventBasedBillingSegmentErrorDetails
    err := json.Unmarshal(input, &temp)
    if err != nil {
    	return err
    }
    additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "segments", "price_point")
    if err != nil {
    	return err
    }
    e.AdditionalProperties = additionalProperties
    
    e.Segments = temp.Segments
    e.PricePoint = temp.PricePoint
    return nil
}

// tempEventBasedBillingSegmentErrorDetails is a temporary struct used for validating the fields of EventBasedBillingSegmentErrorDetails.
type tempEventBasedBillingSegmentErrorDetails  struct {
    Segments   map[string]interface{} `json:"segments,omitempty"`
    PricePoint []string               `json:"price_point,omitempty"`
}
