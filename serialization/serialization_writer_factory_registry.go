package serialization

import (
	"errors"
	"strings"
	"sync"
)

// SerializationWriterFactoryRegistry is a factory holds a list of all the registered factories for the various types of nodes.
type SerializationWriterFactoryRegistry struct {
	lock *sync.RWMutex

	// ContentTypeAssociatedFactories list of factories that are registered by content type.
	//
	// When interacting with this field, please make use of Lock and Unlock methods to ensure thread safety.
	ContentTypeAssociatedFactories map[string]SerializationWriterFactory
}

func NewSerializationWriterFactoryRegistry() *SerializationWriterFactoryRegistry {
	return &SerializationWriterFactoryRegistry{
		lock:                           &sync.RWMutex{},
		ContentTypeAssociatedFactories: make(map[string]SerializationWriterFactory),
	}
}

// DefaultSerializationWriterFactoryInstance is the default singleton instance of the registry to be used when registering new factories that should be available by default.
var DefaultSerializationWriterFactoryInstance = NewSerializationWriterFactoryRegistry()

// GetValidContentType returns the valid content type for the SerializationWriterFactoryRegistry
func (m *SerializationWriterFactoryRegistry) GetValidContentType() (string, error) {
	return "", errors.New("the registry supports multiple content types. Get the registered factory instead")
}

// GetSerializationWriter returns the relevant SerializationWriter instance for the given content type
func (m *SerializationWriterFactoryRegistry) GetSerializationWriter(contentType string) (SerializationWriter, error) {
	if m == nil {
		return nil, errors.New("registry is nil")
	}
	trimmed := strings.TrimSpace(contentType)
	if trimmed == "" {
		return nil, errors.New("the content type is empty")
	}
	vendorSpecificContentType := strings.TrimSpace(strings.Split(trimmed, ";")[0])
	factory, ok := m.lookupFactory(vendorSpecificContentType)
	if ok {
		return factory.GetSerializationWriter(vendorSpecificContentType)
	}
	lowerVendorSpecific := strings.ToLower(vendorSpecificContentType)
	if lowerVendorSpecific != vendorSpecificContentType {
		if factory, ok = m.lookupFactory(lowerVendorSpecific); ok {
			return factory.GetSerializationWriter(lowerVendorSpecific)
		}
	}
	cleanedContentType := contentTypeVendorCleanupPattern.ReplaceAllString(vendorSpecificContentType, "")
	factory, ok = m.lookupFactory(cleanedContentType)
	if ok {
		return factory.GetSerializationWriter(cleanedContentType)
	}
	lowerCleaned := strings.ToLower(cleanedContentType)
	if lowerCleaned != cleanedContentType {
		if factory, ok = m.lookupFactory(lowerCleaned); ok {
			return factory.GetSerializationWriter(lowerCleaned)
		}
	}
	return nil, errors.New("Content type " + cleanedContentType + " does not have a factory registered to be parsed")
}

// Release the lock before calling the factory, which may itself use the registry.
func (m *SerializationWriterFactoryRegistry) lookupFactory(contentType string) (SerializationWriterFactory, bool) {
	if m.lock != nil {
		m.lock.RLock()
		defer m.lock.RUnlock()
	}
	factory, ok := m.ContentTypeAssociatedFactories[contentType]
	return factory, ok
}

func (m *SerializationWriterFactoryRegistry) Lock() {
	if m == nil || m.lock == nil {
		return
	}
	m.lock.Lock()
}

func (m *SerializationWriterFactoryRegistry) Unlock() {
	if m == nil || m.lock == nil {
		return
	}
	m.lock.Unlock()
}
