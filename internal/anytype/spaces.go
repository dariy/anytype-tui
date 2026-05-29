package anytype

import (
	"context"
	"fmt"
	"sort"

	"google.golang.org/protobuf/types/known/structpb"

	pb "github.com/dariy/anytype-tui/gen/pb"
	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
)

// AccountInfo holds the essential info returned by WorkspaceOpen.
type AccountInfo struct {
	HomeObjectID    string
	ArchiveObjectID string
	SpaceID         string
}

// OpenWorkspace calls WorkspaceOpen and returns account info for the space.
func (c *Client) OpenWorkspace(ctx context.Context, spaceID string) (*AccountInfo, error) {
	resp, err := c.stub.WorkspaceOpen(ctx, &pb.Rpc_Workspace_Open_Request{
		SpaceId: spaceID,
	})
	if err != nil {
		return nil, fmt.Errorf("WorkspaceOpen: %w", err)
	}
	if resp.Error != nil && resp.Error.Code != pb.Rpc_Workspace_Open_Response_Error_NULL {
		return nil, fmt.Errorf("WorkspaceOpen: %s", resp.Error.Description)
	}
	info := &AccountInfo{}
	if resp.Info != nil {
		info.HomeObjectID = resp.Info.HomeObjectId
		info.ArchiveObjectID = resp.Info.ArchiveObjectId
		info.SpaceID = resp.Info.AccountSpaceId
	}
	return info, nil
}

// SpaceInfo is a compact summary of an Anytype workspace.
type SpaceInfo struct {
	ID        string
	Name      string
	IsDeleted bool
}

// GetSpaces searches the tech space for spaceView objects (layout=18) and
// returns the user-visible spaces. WorkspaceGetAll panics in this daemon
// version, so we enumerate via ObjectSearch instead.
func (c *Client) GetSpaces(ctx context.Context, query string) ([]SpaceInfo, error) {
	resp, err := c.stub.ObjectSearch(ctx, &pb.Rpc_Object_Search_Request{
		SpaceId:  c.TechSpaceID,
		FullText: query,
		Filters: []*model.Block_Content_Dataview_Filter{
			{
				RelationKey: "layout",
				Condition:   model.Block_Content_Dataview_Filter_Equal,
				Value:       structpb.NewNumberValue(float64(model.ObjectType_spaceView)),
			},
			{
				RelationKey: "spaceType",
				Condition:   model.Block_Content_Dataview_Filter_NotEqual,
				Value:       structpb.NewNumberValue(float64(model.SpaceType_SpaceTypeTech)),
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("ObjectSearch(spaceViews): %w", err)
	}

	var spaces []SpaceInfo
	for _, rec := range resp.Records {
		targetID := StringField(rec, "targetSpaceId")
		if targetID == "" {
			continue
		}
		name := StringField(rec, "name")
		if name == "" {
			name = StringField(rec, "title")
		}
		if name == "" {
			name = StringField(rec, "snippet")
		}
		if name == "" {
			name = targetID
		}
		isDeleted := BoolField(rec, "isDeleted")
		spaces = append(spaces, SpaceInfo{
			ID:        targetID,
			Name:      name,
			IsDeleted: isDeleted,
		})
	}

	sort.Slice(spaces, func(i, j int) bool { return spaces[i].Name < spaces[j].Name })
	return spaces, nil
}

