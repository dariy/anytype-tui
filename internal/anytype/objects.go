package anytype

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/structpb"

	pb "github.com/dariy/anytype-tui/gen/pb"
	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
)

// ObjectSummary is a compact summary of an Anytype object.
type ObjectSummary struct {
	ID           string
	Name         string
	TypeName     string
	IconEmoji    string
	LastModified string // formatted for display
}

// ObjectContent holds the parsed result of ObjectShow.
type ObjectContent struct {
	RootID        string
	Blocks        []*model.Block
	Details       map[string]*structpb.Struct // objectId → details
	RelationLinks []*model.RelationLink
	Relations     []*model.Relation // deprecated in API, but carries selectDict for option resolution
	Name          string
	Type          model.SmartBlockType
	Layout        model.ObjectType_Layout
}

// SearchObjects fetches objects matching query in spaceId, sorted by last-modified desc.
// Pass an empty query for all objects.
func (c *Client) SearchObjects(ctx context.Context, spaceID, query string, limit int32) ([]ObjectSummary, error) {
	resp, err := c.stub.ObjectSearch(ctx, &pb.Rpc_Object_Search_Request{
		SpaceId:  spaceID,
		FullText: query,
		Sorts: []*model.Block_Content_Dataview_Sort{
			{
				RelationKey: "lastModifiedDate",
				Type:        model.Block_Content_Dataview_Sort_Desc,
			},
		},
		Limit: 5000,
	})
	if err != nil {
		return nil, fmt.Errorf("ObjectSearch: %w", err)
	}
	if resp.Error != nil && resp.Error.Code != pb.Rpc_Object_Search_Response_Error_NULL {
		return nil, fmt.Errorf("ObjectSearch: %s", resp.Error.Description)
	}

	results := make([]ObjectSummary, 0, len(resp.Records))
	for _, rec := range resp.Records {
		name := StringField(rec, "name")
		if name == "" {
			name = StringField(rec, "title")
		}
		if name == "" {
			name = StringField(rec, "snippet")
		}

		typeName := StringField(rec, "typeDisplayName")
		if typeName == "" {
			typeName = StringField(rec, "typeName")
		}
		if typeName == "" {
			typeName = AnyFieldToString(rec, "type")
		}
		if typeName == "" {
			typeName = AnyFieldToString(rec, "objectType")
		}
		if typeName == "" {
			typeName = AnyFieldToString(rec, "layout")
		}
		if typeName == "" {
			typeName = "Other"
		}

		results = append(results, ObjectSummary{
			ID:        StringField(rec, "id"),
			Name:      name,
			TypeName:  typeName,
			IconEmoji: StringField(rec, "iconEmoji"),
		})
	}
	return results, nil
}

// ShowObject calls ObjectShow (lightweight snapshot, no edit session required).
// The returned ObjectContent contains all blocks and details for rendering.
func (c *Client) ShowObject(ctx context.Context, spaceID, objectID string) (*ObjectContent, error) {
	resp, err := c.stub.ObjectShow(ctx, &pb.Rpc_Object_Show_Request{
		ObjectId: objectID,
		SpaceId:  spaceID,
	})
	if err != nil {
		return nil, fmt.Errorf("ObjectShow: %w", err)
	}
	if resp.Error != nil && resp.Error.Code != pb.Rpc_Object_Show_Response_Error_NULL {
		return nil, fmt.Errorf("ObjectShow: %s", resp.Error.Description)
	}

	ov := resp.ObjectView
	if ov == nil {
		return nil, fmt.Errorf("ObjectShow: empty response")
	}

	details := make(map[string]*structpb.Struct, len(ov.Details))
	for _, d := range ov.Details {
		details[d.Id] = d.Details
	}

	name := ""
	layout := model.ObjectType_basic
	if selfDetails, ok := details[objectID]; ok {
		name = StringField(selfDetails, "name")
		if name == "" {
			name = StringField(selfDetails, "title")
		}
		if name == "" {
			name = StringField(selfDetails, "snippet")
		}
		layoutNum := NumberField(selfDetails, "layout")
		layout = model.ObjectType_Layout(int32(layoutNum))
	}

	return &ObjectContent{
		RootID:        ov.RootId,
		Blocks:        ov.Blocks,
		Details:       details,
		RelationLinks: ov.RelationLinks,
		Relations:     ov.Relations,
		Name:          name,
		Type:          ov.Type,
		Layout:        layout,
	}, nil
}

