package labextract

import (
	"context"
	"strings"
	"testing"
)

func TestParseImagingSuggestion_PrefersDayFirstRawDate(t *testing.T) {
	t.Parallel()

	raw := `{
		"study_type": "Ultrasound",
		"study_date": "2026-02-12",
		"study_date_raw": "02/12/2026",
		"findings": "No focal lesions.",
		"notes": ""
	}`

	s, err := ParseImagingSuggestion(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.StudyDate != "2026-12-02" {
		t.Errorf("expected day-first study_date 2026-12-02, got %q", s.StudyDate)
	}
	if s.StudyType != "Ultrasound" {
		t.Errorf("expected study_type Ultrasound, got %q", s.StudyType)
	}
	if s.Findings != "No focal lesions." {
		t.Errorf("expected findings preserved, got %q", s.Findings)
	}
}

func TestParseImagingSuggestion_FallsBackWhenRawDateUnusable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "raw absent", raw: `{"study_date":"2026-04-15"}`},
		{name: "raw year first", raw: `{"study_date":"2026-04-15","study_date_raw":"2026-04-15"}`},
		{name: "raw invalid", raw: `{"study_date":"2026-04-15","study_date_raw":"31/02/2026"}`},
		{name: "raw empty", raw: `{"study_date":"2026-04-15","study_date_raw":""}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, err := ParseImagingSuggestion(tc.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if s.StudyDate != "2026-04-15" {
				t.Errorf("expected fallback study_date 2026-04-15, got %q", s.StudyDate)
			}
		})
	}
}

func TestParseImagingSuggestion_EmptyInput(t *testing.T) {
	t.Parallel()

	s, err := ParseImagingSuggestion("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.StudyDate != "" {
		t.Errorf("expected empty study_date, got %q", s.StudyDate)
	}
}

func TestImagingExtractionPrompt_MentionsDayFirstRawDate(t *testing.T) {
	t.Parallel()

	prompt := ImagingExtractionPrompt()
	if !strings.Contains(prompt, "study_date_raw") {
		t.Error("prompt should mention study_date_raw field")
	}
	if !strings.Contains(prompt, "day first") && !strings.Contains(prompt, "day-first") {
		t.Error("prompt should state that dates are day first")
	}
	if !strings.Contains(prompt, "02/12/2026") {
		t.Error("prompt should include the 02/12/2026 example")
	}
}

// imagingCaptureClient records the prompt passed to the imaging extraction call.
type imagingCaptureClient struct {
	response   string
	lastPrompt string
}

func (c *imagingCaptureClient) ExtractLabResults(ctx context.Context, images []ImageData, prompt string) (string, error) {
	c.lastPrompt = prompt
	return c.response, nil
}

func TestExtractImaging_UsesDayFirstPrompt(t *testing.T) {
	t.Parallel()

	client := &imagingCaptureClient{response: `{"study_type":"CT"}`}
	svc := NewService(client)

	_, err := svc.ExtractImaging(context.Background(), []ImageData{{Data: []byte("img"), ContentType: "image/jpeg"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(client.lastPrompt, "study_date_raw") {
		t.Errorf("expected imaging prompt to mention study_date_raw, got: %s", client.lastPrompt)
	}
}
