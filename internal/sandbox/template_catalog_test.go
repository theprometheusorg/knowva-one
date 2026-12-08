package sandbox

import "testing"

func TestIsStandardTemplateRecognizesProviderScopedName(t *testing.T) {
	for _, name := range []string{"knowva-one", "team/knowva-one", "project-b89e/knowva-one"} {
		if !isStandardTemplate(name) {
			t.Fatalf("expected %q to identify the KNOWVA ONE standard template", name)
		}
	}
	if isStandardTemplate("knowva-one-custom") {
		t.Fatal("custom template must not be treated as the standard template")
	}
	if isStandardTemplate(DesktopTemplateName) {
		t.Fatal("the desktop sibling must not be classified as the CLI standard template")
	}
}

func TestIsDesktopTemplateRecognizesProviderScopedName(t *testing.T) {
	for _, name := range []string{"knowva-one-desktop", "team/knowva-one-desktop", "project-b89e/KNOWVA-ONE-Desktop"} {
		if !isDesktopTemplate(name) {
			t.Fatalf("expected %q to identify the KNOWVA ONE desktop template", name)
		}
	}
	if isDesktopTemplate("knowva-one") {
		t.Fatal("the CLI template must not be classified as desktop")
	}
	if isDesktopTemplate("knowva-one-desktop-custom") {
		t.Fatal("a similarly prefixed custom name must not be the desktop template")
	}
}

func TestClassifyKnowvaOneTemplatePrefersNameOverImage(t *testing.T) {
	standard, desktop := classifyKnowvaOneTemplate(DesktopTemplateName, DefaultDockerImage)
	if standard || !desktop {
		t.Fatalf(
			"named desktop template must be desktop even if the image repo matches CLI, got standard=%v desktop=%v",
			standard, desktop,
		)
	}
	standard, desktop = classifyKnowvaOneTemplate(StandardTemplateName, DefaultDesktopDockerImage)
	if !standard || desktop {
		t.Fatalf(
			"named CLI template must stay CLI even if the image tag is desktop, got standard=%v desktop=%v",
			standard, desktop,
		)
	}
}

func TestClassifyKnowvaOneTemplateNamelessImageUsesTag(t *testing.T) {
	standard, desktop := classifyKnowvaOneTemplate("", DefaultDockerImage)
	if !standard || desktop {
		t.Fatalf("CLI image with no name must be standard, got standard=%v desktop=%v", standard, desktop)
	}
	standard, desktop = classifyKnowvaOneTemplate("", DefaultDesktopDockerImage)
	if standard || !desktop {
		t.Fatalf("desktop image with no name must be desktop, got standard=%v desktop=%v", standard, desktop)
	}
	standard, desktop = classifyKnowvaOneTemplate("", DefaultCubeDesktopTemplateImage)
	if standard || !desktop {
		t.Fatalf("Cube desktop image with no name must be desktop, got standard=%v desktop=%v", standard, desktop)
	}
}
