package codexsdk

import "strings"

// UserInputType represents the type of a user input segment.
type UserInputType string

const (
	UserInputText       UserInputType = "text"
	UserInputLocalImage UserInputType = "local_image"
)

// UserInput represents a single segment of user input: either text or a local
// image path.
type UserInput struct {
	Type UserInputType
	Text string // for text type
	Path string // for local_image type
}

// Input represents user input to the agent. It can be a simple string or a
// multi-part input with text and images.
type Input struct {
	text    string
	parts   []UserInput
	isMulti bool
}

// StringInput creates an Input from a simple text string.
func StringInput(text string) Input {
	return Input{text: text}
}

// MultiInput creates a multi-part Input from one or more UserInput segments.
func MultiInput(parts ...UserInput) Input {
	return Input{parts: parts, isMulti: true}
}

// TextInput creates a text UserInput segment.
func TextInput(text string) UserInput {
	return UserInput{Type: UserInputText, Text: text}
}

// ImageInput creates a local image UserInput segment.
func ImageInput(path string) UserInput {
	return UserInput{Type: UserInputLocalImage, Path: path}
}

// normalizeInput returns the combined prompt text and image paths from an Input.
func normalizeInput(input Input) (prompt string, images []string) {
	if !input.isMulti {
		return input.text, nil
	}
	var promptParts []string
	for _, part := range input.parts {
		switch part.Type {
		case UserInputText:
			promptParts = append(promptParts, part.Text)
		case UserInputLocalImage:
			images = append(images, part.Path)
		}
	}
	return strings.Join(promptParts, "\n\n"), images
}
