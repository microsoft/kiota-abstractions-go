package serialization

import (
	"errors"
	re "regexp"
	"strings"
	"sync"
)

// ParseNodeFactoryRegistry holds a list of all the registered factories for the various types of nodes.
type ParseNodeFactoryRegistry struct {
	lock *sync.RWMutex

	// ContentTypeAssociatedFactories maps content types onto the relevant factory.
	//
	// When interacting with this field, please make use of Lock and Unlock methods to ensure thread safety.
	ContentTypeAssociatedFactories map[string]ParseNodeFactory
}

func NewParseNodeFactoryRegistry() *ParseNodeFactoryRegistry {
	return &ParseNodeFactoryRegistry{
		lock:                           &sync.RWMutex{},
		ContentTypeAssociatedFactories: make(map[string]ParseNodeFactory),
	}
}

// DefaultParseNodeFactoryInstance is the default singleton instance of the registry to be used when registering new factories that should be available by default.
var DefaultParseNodeFactoryInstance = NewParseNodeFactoryRegistry()

// GetValidContentType returns the valid content type for the ParseNodeFactoryRegistry
func (m *ParseNodeFactoryRegistry) GetValidContentType() (string, error) {
	return "", errors.New("the registry supports multiple content types. Get the registered factory instead")
}

var contentTypeVendorCleanupPattern = re.MustCompile(`[^/]+\+`)

// GetRootParseNode returns a new ParseNode instance that is the root of the content
func (m *ParseNodeFactoryRegistry) GetRootParseNode(contentType string, content []byte) (ParseNode, error) {
	if m == nil {
		return nil, errors.New("registry is nil")
	}
	trimmed := strings.TrimSpace(contentType)
	if trimmed == "" {
		return nil, errors.New("contentType is required")
	}
	if content == nil {
		return nil, errors.New("content is required")
	}
	vendorSpecificContentType := strings.TrimSpace(strings.Split(trimmed, ";")[0])
	factory, ok := m.lookupFactory(vendorSpecificContentType)
	if ok {
		return factory.GetRootParseNode(vendorSpecificContentType, content)
	}
	lowerVendorSpecific := strings.ToLower(vendorSpecificContentType)
	if lowerVendorSpecific != vendorSpecificContentType {
		if factory, ok = m.lookupFactory(lowerVendorSpecific); ok {
			return factory.GetRootParseNode(lowerVendorSpecific, content)
		}
	}
	cleanedContentType := contentTypeVendorCleanupPattern.ReplaceAllString(vendorSpecificContentType, "")
	factory, ok = m.lookupFactory(cleanedContentType)
	if ok {
		return factory.GetRootParseNode(cleanedContentType, content)
	}
	lowerCleaned := strings.ToLower(cleanedContentType)
	if lowerCleaned != cleanedContentType {
		if factory, ok = m.lookupFactory(lowerCleaned); ok {
			return factory.GetRootParseNode(lowerCleaned, content)
		}
	}
	return nil, errors.New("content type " + cleanedContentType + " does not have a factory registered to be parsed")
}

// Release the lock before calling the factory, which may itself use the registry.
func (m *ParseNodeFactoryRegistry) lookupFactory(contentType string) (ParseNodeFactory, bool) {
	if m.lock != nil {
		m.lock.RLock()
		defer m.lock.RUnlock()
	}
	factory, ok := m.ContentTypeAssociatedFactories[contentType]
	return factory, ok
}

func (m *ParseNodeFactoryRegistry) Lock() {
	if m == nil || m.lock == nil {
		return
	}
	m.lock.Lock()
}

func (m *ParseNodeFactoryRegistry) Unlock() {
	if m == nil || m.lock == nil {
		return
	}
	m.lock.Unlock()
}
