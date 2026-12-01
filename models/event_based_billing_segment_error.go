// Package advancedbilling
// This file was automatically generated for Maxio by APIMATIC v3.0 ( https://www.apimatic.io ).
package models

import (
    "encoding/json"
    "fmt"
)

// EventBasedBillingSegmentError represents a EventBasedBillingSegmentError struct.
type EventBasedBillingSegmentError struct {
    // The key of the object would be a number (an index in the request array) where the error occurred. In the value object, the key represents the field and the value is an array with error messages. In most cases, this object would contain just one key.
    Segments             map[string]interface{} `json:"segments,omitempty"`
    PricePoint           []string               `json:"price_point,omitempty"`
    AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for EventBasedBillingSegmentError,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (e EventBasedBillingSegmentError) String() string {
    return fmt.Sprintf(
    	"EventBasedBillingSegmentError[Segments=%v, PricePoint=%v, AdditionalProperties=%v]",
    	e.Segments, e.PricePoint, e.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for EventBasedBillingSegmentError.
// It customizes the JSON marshaling process for EventBasedBillingSegmentError objects.
func (e EventBasedBillingSegmentError) MarshalJSON() (
    []byte,
    error) {
    if err := DetectConflictingProperties(e.AdditionalProperties,
        "segments", "price_point"); err != nil {
        return []byte{}, err
    }
    return json.Marshal(e.toMap())
}

// toMap converts the EventBasedBillingSegmentError object to a map representation for JSON marshaling.
func (e EventBasedBillingSegmentError) toMap() map[string]any {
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

// UnmarshalJSON implements the json.Unmarshaler interface for EventBasedBillingSegmentError.
// It customizes the JSON unmarshaling process for EventBasedBillingSegmentError objects.
func (e *EventBasedBillingSegmentError) UnmarshalJSON(input []byte) error {
    var temp tempEventBasedBillingSegmentError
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

// tempEventBasedBillingSegmentError is a temporary struct used for validating the fields of EventBasedBillingSegmentError.
type tempEventBasedBillingSegmentError  struct {
    Segments   map[string]interface{} `json:"segments,omitempty"`
    PricePoint []string               `json:"price_point,omitempty"`
}
