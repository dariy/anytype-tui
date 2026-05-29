package objects

import "strings"

// TypeIcon returns a display icon for an object based on its type name.
// If iconEmoji is non-empty, it takes precedence.
func TypeIcon(iconEmoji, typeName string) string {
	if iconEmoji != "" {
		return iconEmoji
	}
	switch typeName {
	case "ot-task", "2":
		return "☑"
	case "ot-bookmark", "11":
		return "🔖"
	case "ot-image", "8":
		return "🖼"
	case "ot-file", "6":
		return "📎"
	case "ot-set", "3":
		return "🗃"
	case "ot-collection", "14":
		return "🗃"
	case "ot-space", "10":
		return "🌐"
	case "ot-profile", "ot-participant", "ot-person", "ot-contact", "1":
		return "👤"
	case "ot-audio", "15":
		return "🎵"
	case "ot-video", "16":
		return "🎬"
	case "ot-book":
		return "📖"
	case "ot-event":
		return "📅"
	case "ot-recipe":
		return "🍳"
	case "ot-place":
		return "📍"
	case "ot-project":
		return "🏗"
	case "ot-page", "0":
		return "📄"
	case "ot-note", "9":
		return "📝"
	case "ot-relation", "5":
		return "Property"
	case "ot-type", "4":
		return "Type"
	default:
		return "📄"
	}
}

// TypeDisplayName returns a human-readable name for a type ID.
func TypeDisplayName(typeName string) string {
	// Handle dot-separated IDs like type.ot.page
	parts := strings.Split(typeName, ".")
	if len(parts) > 0 {
		typeName = parts[len(parts)-1]
	}

	switch typeName {
	case "ot-task", "task", "2":
		return "Task"
	case "ot-bookmark", "bookmark", "11":
		return "Bookmark"
	case "ot-image", "image", "8":
		return "Image"
	case "ot-file", "file", "6":
		return "File"
	case "ot-set", "set", "3":
		return "Set"
	case "ot-collection", "collection", "14":
		return "Collection"
	case "ot-space", "space", "10":
		return "Space"
	case "ot-profile", "profile", "1":
		return "Profile"
	case "ot-participant", "participant":
		return "Participant"
	case "ot-audio", "audio", "15":
		return "Audio"
	case "ot-video", "video", "16":
		return "Video"
	case "ot-page", "page", "0":
		return "Page"
	case "ot-note", "note", "9":
		return "Note"
	case "ot-project", "project":
		return "Project"
	case "ot-contact", "contact":
		return "Contact"
	case "ot-event", "event":
		return "Event"
	case "ot-recipe", "recipe":
		return "Recipe"
	case "ot-book", "book":
		return "Book"
	case "ot-movie", "movie":
		return "Movie"
	case "ot-person", "person":
		return "Person"
	case "ot-place", "place":
		return "Place"
	case "ot-relation", "relation", "5":
		return "Relation"
	case "ot-type", "type", "4":
		return "Type"
	case "18":
		return "Space View"
	}

	if len(typeName) > 3 && typeName[:3] == "ot-" {
		return strings.Title(typeName[3:])
	}

	// If it looks like a CID (starts with Bafy or similar) or is very long, it's likely an un-resolved ID.
	if len(typeName) > 30 || strings.HasPrefix(typeName, "Bafy") || strings.HasPrefix(typeName, "bafy") {
		return "Other"
	}

	return strings.Title(typeName)
}
