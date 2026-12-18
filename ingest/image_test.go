package ingest

import (
	"context"
	"github.com/apoorvpan/AppuChatBox/vector"
	"strconv"
	"testing"
)

type imageTestEmbedder struct{}

func (imageTestEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	for i := range vectors {
		vectors[i] = []float32{1}
	}
	return vectors, nil
}

type imageTestStore struct {
	docs []vector.Document
}

func (s *imageTestStore) Upsert(_ context.Context, docs []vector.Document) error {
	s.docs = docs
	return nil
}
func (*imageTestStore) Query(context.Context, []float32, int) ([]vector.Result, error) {
	return nil, nil
}
func (*imageTestStore) Delete(context.Context, []string) error       { return nil }
func (*imageTestStore) DeleteBySource(context.Context, string) error { return nil }
func (*imageTestStore) Close() error                                 { return nil }

func TestProcessImageStoresChunkMetadata(t *testing.T) {
	store := &imageTestStore{}
	count, err := ProcessImage(context.Background(), "photo.jpeg", "first second third fourth fifth", Options{ChunkSize: 12, ChunkOverlap: 2}, imageTestEmbedder{}, store)
	if err != nil {
		t.Fatal(err)
	}
	if count < 2 || len(store.docs) != count {
		t.Fatalf("got %d chunks and %d documents", count, len(store.docs))
	}
	for i, doc := range store.docs {
		if doc.Metadata["chunk_index"] != strconv.Itoa(i) || doc.Metadata["image_path"] != "/images/photo.jpeg" {
			t.Fatalf("document %d has incorrect metadata: %#v", i, doc.Metadata)
		}
	}
}
