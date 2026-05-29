package anytype

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/structpb"
)

// StringField returns the string value of a key from a structpb.Struct, or "" if absent.
func StringField(s *structpb.Struct, key string) string {
	if s == nil {
		return ""
	}
	v, ok := s.Fields[key]
	if !ok {
		return ""
	}
	return v.GetStringValue()
}

// AnyFieldToString returns a string representation of a key's value, regardless of its type.
func AnyFieldToString(s *structpb.Struct, key string) string {
	if s == nil {
		return ""
	}
	v, ok := s.Fields[key]
	if !ok {
		return ""
	}
	switch x := v.Kind.(type) {
	case *structpb.Value_StringValue:
		return x.StringValue
	case *structpb.Value_NumberValue:
		return fmt.Sprintf("%.0f", x.NumberValue)
	case *structpb.Value_BoolValue:
		return fmt.Sprintf("%v", x.BoolValue)
	default:
		return ""
	}
}

// NumberField returns the float64 value of a key from a structpb.Struct, or 0 if absent.
func NumberField(s *structpb.Struct, key string) float64 {
	if s == nil {
		return 0
	}
	v, ok := s.Fields[key]
	if !ok {
		return 0
	}
	return v.GetNumberValue()
}

// BoolField returns the bool value of a key from a structpb.Struct, or false if absent.
func BoolField(s *structpb.Struct, key string) bool {
	if s == nil {
		return false
	}
	v, ok := s.Fields[key]
	if !ok {
		return false
	}
	return v.GetBoolValue()
}

// TimeField returns a time.Time from a Unix-timestamp number field, or zero if absent.
func TimeField(s *structpb.Struct, key string) time.Time {
	n := NumberField(s, key)
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(int64(n), 0)
}
