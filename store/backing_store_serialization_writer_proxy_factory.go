package store

import (
	"errors"
	"strings"
	"unicode"

	"github.com/microsoft/kiota-abstractions-go/serialization"
)

type normalizedFieldEntry struct {
	serializedName string
	ambiguous      bool
}

func normalizeSerializationKey(key string) string {
	var b strings.Builder
	b.Grow(len(key))
	for _, r := range key {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func buildNormalizedFieldIndex(fieldDeserializers map[string]func(serialization.ParseNode) error) map[string]normalizedFieldEntry {
	index := make(map[string]normalizedFieldEntry, len(fieldDeserializers))
	for serializedName := range fieldDeserializers {
		norm := normalizeSerializationKey(serializedName)
		if norm == "" {
			continue
		}
		if existing, exists := index[norm]; exists && existing.serializedName != serializedName {
			index[norm] = normalizedFieldEntry{ambiguous: true}
		} else {
			index[norm] = normalizedFieldEntry{serializedName: serializedName}
		}
	}
	return index
}

func resolveSerializedNullKey(
	backingKey string,
	fieldDeserializers map[string]func(serialization.ParseNode) error,
	normalizedIndex map[string]normalizedFieldEntry,
) string {
	if len(fieldDeserializers) == 0 {
		return backingKey
	}
	if _, exact := fieldDeserializers[backingKey]; exact {
		return backingKey
	}
	if entry, ok := normalizedIndex[normalizeSerializationKey(backingKey)]; ok && !entry.ambiguous {
		return entry.serializedName
	}
	if strings.HasSuffix(backingKey, "Escaped") {
		trimmed := strings.TrimSuffix(backingKey, "Escaped")
		if _, exact := fieldDeserializers[trimmed]; exact {
			return trimmed
		}
		if entry, ok := normalizedIndex[normalizeSerializationKey(trimmed)]; ok && !entry.ambiguous {
			return entry.serializedName
		}
	}
	return backingKey
}

// BackingStoreSerializationWriterProxyFactory Backing Store implementation for serialization.SerializationWriterFactory
type BackingStoreSerializationWriterProxyFactory struct {
	factory serialization.SerializationWriterFactory
}

func (b *BackingStoreSerializationWriterProxyFactory) GetValidContentType() (string, error) {
	if b == nil || b.factory == nil {
		return "", errors.New("factory is nil")
	}
	return b.factory.GetValidContentType()
}

func (b *BackingStoreSerializationWriterProxyFactory) GetSerializationWriter(contentType string) (serialization.SerializationWriter, error) {
	if b == nil || b.factory == nil {
		return nil, errors.New("factory is nil")
	}
	return b.factory.GetSerializationWriter(contentType)
}

// NewBackingStoreSerializationWriterProxyFactory Initializes a new instance of BackingStoreSerializationWriterProxyFactory
func NewBackingStoreSerializationWriterProxyFactory(factory serialization.SerializationWriterFactory) *BackingStoreSerializationWriterProxyFactory {
	if b, ok := factory.(*BackingStoreSerializationWriterProxyFactory); ok {
		if b == nil {
			return nil
		}
		return b
	}
	if factory == nil {
		return nil
	}
	proxyFactory := serialization.NewSerializationWriterProxyFactory(factory, func(parsable serialization.Parsable) error {
		if backedModel, ok := parsable.(BackedModel); ok && backedModel.GetBackingStore() != nil {
			backedModel.GetBackingStore().SetReturnOnlyChangedValues(true)
		}
		return nil
	}, func(parsable serialization.Parsable) error {
		if backedModel, ok := parsable.(BackedModel); ok && backedModel.GetBackingStore() != nil {
			store := backedModel.GetBackingStore()
			store.SetReturnOnlyChangedValues(false)
			store.SetInitializationCompleted(true)
		}
		return nil
	}, func(parsable serialization.Parsable, writer serialization.SerializationWriter) error {
		if backedModel, ok := parsable.(BackedModel); ok && backedModel.GetBackingStore() != nil {
			nilValues := backedModel.GetBackingStore().EnumerateKeysForValuesChangedToNil()
			if len(nilValues) == 0 {
				return nil
			}
			fieldDeserializers := parsable.GetFieldDeserializers()
			var normalizedIndex map[string]normalizedFieldEntry
			for _, k := range nilValues {
				if len(fieldDeserializers) > 0 && normalizedIndex == nil {
					if _, exact := fieldDeserializers[k]; !exact {
						normalizedIndex = buildNormalizedFieldIndex(fieldDeserializers)
					}
				}
				err := writer.WriteNullValue(resolveSerializedNullKey(k, fieldDeserializers, normalizedIndex))
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return &BackingStoreSerializationWriterProxyFactory{
		factory: proxyFactory,
	}
}
