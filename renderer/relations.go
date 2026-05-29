package renderer

import (
	"fmt"
	"strings"
	"time"

	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
	"google.golang.org/protobuf/types/known/structpb"
)

// FormatRelationValue formats a relation field value for terminal display.
// selectDict maps option IDs to human-readable text for status/tag/multiSelect fields.
// linkedDetails maps object IDs to their details structs for object-type fields.
func FormatRelationValue(
	v *structpb.Value,
	format model.RelationFormat,
	selectDict map[string]string,
	linkedDetails map[string]*structpb.Struct,
) string {
	if v == nil {
		return ""
	}

	switch format {
	case model.RelationFormat_shorttext, model.RelationFormat_longtext, model.RelationFormat_url,
		model.RelationFormat_email, model.RelationFormat_phone:
		return v.GetStringValue()

	case model.RelationFormat_number:
		return fmt.Sprintf("%g", v.GetNumberValue())

	case model.RelationFormat_date:
		n := v.GetNumberValue()
		if n == 0 {
			return ""
		}
		return time.Unix(int64(n), 0).Format("2006-01-02")

	case model.RelationFormat_checkbox:
		if v.GetBoolValue() {
			return "✓"
		}
		return "✗"

	case model.RelationFormat_status, model.RelationFormat_tag:
		return resolveOptionIDs(v, selectDict)

	case model.RelationFormat_object:
		return resolveObjectIDs(v, linkedDetails)

	case model.RelationFormat_file:
		return resolveObjectIDs(v, linkedDetails)

	default:
		str := v.GetStringValue()
		if str != "" {
			return str
		}
		n := v.GetNumberValue()
		if n != 0 {
			return fmt.Sprintf("%g", n)
		}
		return ""
	}
}

// resolveOptionIDs resolves a list value of option IDs to their text labels.
func resolveOptionIDs(v *structpb.Value, dict map[string]string) string {
	if lv := v.GetListValue(); lv != nil {
		var parts []string
		for _, item := range lv.Values {
			id := item.GetStringValue()
			if text, ok := dict[id]; ok {
				parts = append(parts, text)
			} else {
				parts = append(parts, id)
			}
		}
		return strings.Join(parts, ", ")
	}
	// Single string value.
	id := v.GetStringValue()
	if text, ok := dict[id]; ok {
		return text
	}
	return id
}

// resolveObjectIDs resolves a list of object IDs to their names.
func resolveObjectIDs(v *structpb.Value, details map[string]*structpb.Struct) string {
	resolveOne := func(id string) string {
		if d, ok := details[id]; ok {
			if name := d.Fields["name"].GetStringValue(); name != "" {
				return name
			}
		}
		return id
	}

	if lv := v.GetListValue(); lv != nil {
		var parts []string
		for _, item := range lv.Values {
			parts = append(parts, resolveOne(item.GetStringValue()))
		}
		return strings.Join(parts, ", ")
	}
	return resolveOne(v.GetStringValue())
}

// BuildSelectDict builds an option ID → text map from a slice of Relation objects.
func BuildSelectDict(relations []*model.Relation, key string) map[string]string {
	dict := map[string]string{}
	for _, r := range relations {
		if r.Key != key {
			continue
		}
		for _, opt := range r.SelectDict {
			dict[opt.Id] = opt.Text
		}
	}
	return dict
}
