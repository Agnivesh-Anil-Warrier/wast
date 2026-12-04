
package main

import (
    "testing"

    "go.mau.fi/whatsmeow"
    "go.mau.fi/whatsmeow/proto/waE2E"
    "google.golang.org/protobuf/proto"
)

func TestAudioStickerMessageSerialization(t *testing.T) {
    stickerUpload := whatsmeow.UploadResponse{
        URL:        "https://example.com/sticker",
        DirectPath: "/sticker",
        FileSHA256: []byte("sticker-hash"),
        FileEncSHA256: []byte("encrypted-sticker-hash"),
        MediaKey:   []byte("sticker-key"),
        FileLength: 1000,
    }

    audioUpload := whatsmeow.UploadResponse{
        URL:        "https://example.com/audio",
        DirectPath: "/audio",
        FileSHA256: []byte("audio-hash"),
        FileEncSHA256: []byte("encrypted-audio-hash"),
        MediaKey:   []byte("audio-key"),
        FileLength: 2000,
    }

    message := buildAudioStickerMessage(
        stickerUpload,
        audioUpload,
        8,
    )

    if message.GetAudioStickerMessage() == nil {
        t.Fatal("outer AudioStickerMessage is missing")
    }

    inner := message.GetAudioStickerMessage().GetMessage()
    if inner == nil || inner.GetStickerMessage() == nil {
        t.Fatal("nested StickerMessage is missing")
    }

    sticker := inner.GetStickerMessage()
    if sticker.GetAudio() == nil {
        t.Fatal("embedded audio oneof is missing")
    }

    audio := sticker.GetAudio().(*waE2E.StickerMessage_AudioMessage).AudioMessage
    if audio == nil {
        t.Fatal("embedded AudioMessage is missing")
    }

    if audio.GetSeconds() != 8 {
        t.Fatalf("expected duration 8, got %d", audio.GetSeconds())
    }

    if audio.GetMimetype() != "audio/ogg; codecs=opus" {
        t.Fatalf("unexpected audio MIME type: %s", audio.GetMimetype())
    }

    encoded, err := proto.Marshal(message)
    if err != nil {
        t.Fatalf("protobuf serialization failed: %v", err)
    }

    var decoded waE2E.Message
    if err := proto.Unmarshal(encoded, &decoded); err != nil {
        t.Fatalf("protobuf deserialization failed: %v", err)
    }

    if decoded.GetAudioStickerMessage().GetMessage().GetStickerMessage() == nil {
        t.Fatal("nested sticker was lost during serialization")
    }

    t.Logf("Serialization successful: %d bytes", len(encoded))
}
