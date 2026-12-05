package protocol

import (
	"context"
	"testing"
)

func TestOhMyBBVideoDeclaresImagesNumbering(t *testing.T) {
	adapter := officialPackageAdapter(t, "ohmybb-video.yingce-plugin", "ohmybb-video")
	meta := adapter.Metadata()
	if meta.VideoReferences == nil {
		t.Fatal("ohmybb-video must declare videoReferences")
	}
	if meta.VideoReferences.Layout != "images" || meta.VideoReferences.Token != "参考图{n}" {
		t.Fatalf("videoReferences = %#v", meta.VideoReferences)
	}
	if err := meta.VideoReferences.CheckNumbering("ohmybb-video", "wb-seedance-2-fast"); err != nil {
		t.Fatalf("CheckNumbering: %v", err)
	}

	request := GenerationRequest{
		Model: "wb-seedance-2-fast", Prompt: "参考图1走进网吧", Duration: 9, AspectRatio: "16:9",
		Images: []MediaReference{{ID: "scene", URL: "https://cdn.example/scene.png", Role: "reference_image", Order: 1}},
	}
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	if body["model"] != "wb-seedance-2-fast" || body["prompt"] != "参考图1走进网吧" {
		t.Fatalf("body = %#v", body)
	}
	if _, ok := body["size"]; ok {
		t.Fatalf("ohmybb-video must keep ratio, not size: %#v", body)
	}
	if body["ratio"] != "16:9" {
		t.Fatalf("ratio = %#v", body["ratio"])
	}
	images, _ := body["images"].([]any)
	if len(images) != 1 || images[0] != "https://cdn.example/scene.png" {
		t.Fatalf("images = %#v", body["images"])
	}
	bound, err := meta.VideoReferences.Bind(request, &spec)
	if err != nil || bound.Tokens["scene"] != "参考图1" {
		t.Fatalf("images numbering failed: tokens=%v err=%v", bound.Tokens, err)
	}
}

func TestOhMyBBVideoOmitsEmptyImages(t *testing.T) {
	adapter := officialPackageAdapter(t, "ohmybb-video.yingce-plugin", "ohmybb-video")
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Model: "wb-seedance-2-fast", Prompt: "空镜", Duration: 5,
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	if _, ok := body["images"]; ok {
		t.Fatalf("empty images should be omitted: %#v", body)
	}
}
