package codexsdk

import (
	"testing"
)

func TestStringInput(t *testing.T) {
	input := StringInput("hello world")
	prompt, images := normalizeInput(input)
	if prompt != "hello world" {
		t.Fatalf("expected %q, got %q", "hello world", prompt)
	}
	if len(images) != 0 {
		t.Fatalf("expected 0 images, got %d", len(images))
	}
}

func TestMultiInput_TextOnly(t *testing.T) {
	input := MultiInput(
		TextInput("first"),
		TextInput("second"),
	)
	prompt, images := normalizeInput(input)
	expected := "first\n\nsecond"
	if prompt != expected {
		t.Fatalf("expected %q, got %q", expected, prompt)
	}
	if len(images) != 0 {
		t.Fatalf("expected 0 images, got %d", len(images))
	}
}

func TestMultiInput_ImagesOnly(t *testing.T) {
	input := MultiInput(
		ImageInput("/path/to/img1.png"),
		ImageInput("/path/to/img2.jpg"),
	)
	prompt, images := normalizeInput(input)
	if prompt != "" {
		t.Fatalf("expected empty prompt, got %q", prompt)
	}
	if len(images) != 2 {
		t.Fatalf("expected 2 images, got %d", len(images))
	}
	if images[0] != "/path/to/img1.png" {
		t.Fatalf("expected img1.png, got %s", images[0])
	}
	if images[1] != "/path/to/img2.jpg" {
		t.Fatalf("expected img2.jpg, got %s", images[1])
	}
}

func TestMultiInput_Mixed(t *testing.T) {
	input := MultiInput(
		TextInput("describe this image"),
		ImageInput("/tmp/screenshot.png"),
		TextInput("and also this"),
		ImageInput("/tmp/photo.jpg"),
	)
	prompt, images := normalizeInput(input)
	expected := "describe this image\n\nand also this"
	if prompt != expected {
		t.Fatalf("expected %q, got %q", expected, prompt)
	}
	if len(images) != 2 {
		t.Fatalf("expected 2 images, got %d", len(images))
	}
	if images[0] != "/tmp/screenshot.png" {
		t.Fatalf("expected screenshot.png, got %s", images[0])
	}
	if images[1] != "/tmp/photo.jpg" {
		t.Fatalf("expected photo.jpg, got %s", images[1])
	}
}

func TestStringInput_Empty(t *testing.T) {
	input := StringInput("")
	prompt, images := normalizeInput(input)
	if prompt != "" {
		t.Fatalf("expected empty prompt, got %q", prompt)
	}
	if len(images) != 0 {
		t.Fatalf("expected 0 images, got %d", len(images))
	}
}

func TestMultiInput_Empty(t *testing.T) {
	input := MultiInput()
	prompt, images := normalizeInput(input)
	if prompt != "" {
		t.Fatalf("expected empty prompt, got %q", prompt)
	}
	if images != nil {
		t.Fatalf("expected nil images, got %v", images)
	}
}

func TestTextInputConstructor(t *testing.T) {
	ui := TextInput("hello")
	if ui.Type != UserInputText {
		t.Fatalf("expected type %q, got %q", UserInputText, ui.Type)
	}
	if ui.Text != "hello" {
		t.Fatalf("expected text %q, got %q", "hello", ui.Text)
	}
}

func TestImageInputConstructor(t *testing.T) {
	ui := ImageInput("/path/to/file.png")
	if ui.Type != UserInputLocalImage {
		t.Fatalf("expected type %q, got %q", UserInputLocalImage, ui.Type)
	}
	if ui.Path != "/path/to/file.png" {
		t.Fatalf("expected path %q, got %q", "/path/to/file.png", ui.Path)
	}
}

func TestMultiInput_SingleText(t *testing.T) {
	input := MultiInput(TextInput("solo"))
	prompt, images := normalizeInput(input)
	if prompt != "solo" {
		t.Fatalf("expected %q, got %q", "solo", prompt)
	}
	if len(images) != 0 {
		t.Fatalf("expected 0 images, got %d", len(images))
	}
}
