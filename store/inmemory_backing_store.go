package store

import (
	"errors"
	"math"
	"reflect"
	"strings"

	"github.com/google/uuid"
)

// BackingStoreSubscriber is a function signature for a listener to any changes to a backing store
// It takes a `key` that represents the name of the object that's changed,
// `oldVal` is the previous value
// `newVal` is the newly assigned value
type BackingStoreSubscriber func(key string, oldVal interface{}, newVal interface{})

type InMemoryBackingStore struct {
	returnOnlyChangedValues bool
	initializationCompleted bool
	store                   map[string]interface{}
	subscribers             map[string]BackingStoreSubscriber
	changedValues           map[string]bool
	storedContents          map[string]interface{}
	changeCount             int
}

// NewInMemoryBackingStore returns a new instance of an in memory backing store
// this function also provides an implementation of a BackingStoreFactory
func NewInMemoryBackingStore() BackingStore {
	return &InMemoryBackingStore{
		returnOnlyChangedValues: false,
		initializationCompleted: true,
		store:                   make(map[string]interface{}),
		subscribers:             make(map[string]BackingStoreSubscriber),
		changedValues:           make(map[string]bool),
		storedContents:          make(map[string]interface{}),
	}
}

func (i *InMemoryBackingStore) Get(key string) (interface{}, error) {
	if i == nil || i.store == nil {
		return nil, errors.New("backing store is nil")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New("key cannot be an empty string")
	}

	objectVal := i.store[key]

	if (i.GetReturnOnlyChangedValues() && i.changedValues[key]) || !i.GetReturnOnlyChangedValues() {
		return objectVal, nil
	} else {
		return nil, nil
	}
}

func (i *InMemoryBackingStore) Set(key string, value interface{}) error {
	if i == nil || i.store == nil {
		return errors.New("backing store is nil")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("key cannot be an empty string")
	}

	current := i.store[key]

	// check if objects values have changed
	// a slice or model can also be modified after it was stored, and then be set again
	if current == nil || hasChanged(current, value) ||
		!sameContents(i.storedContents[key], contents(value)) {
		// track changed key
		i.changedValues[key] = i.GetInitializationCompleted()
		i.changeCount++

		// update changed values
		i.store[key] = value
		i.storedContents[key] = contents(value)

		// notify subs
		for _, subscriber := range i.subscribers {
			subscriber(key, current, value)
		}
	}

	return nil
}

func hasChanged(current interface{}, value interface{}) bool {
	kind := reflect.ValueOf(current).Kind()
	if kind == reflect.Map || kind == reflect.Slice || kind == reflect.Struct {
		return !reflect.DeepEqual(current, value)
	} else {
		return current != value
	}
}

// contents records what can change in a value while the value itself stays the same: the
// elements of a slice, or the number of changes made to the backing store of a model.
func contents(value interface{}) interface{} {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Slice:
		if !v.IsNil() {
			elements := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			reflect.Copy(elements, v)
			return elements.Interface()
		}
	case reflect.Pointer:
		if model, ok := value.(BackedModel); ok && !v.IsNil() {
			if modelStore, ok := model.GetBackingStore().(*InMemoryBackingStore); ok && modelStore != nil {
				return modelStore.changeCount
			}
		}
	}
	return nil
}

// sameContents compares two results of contents. Unlike reflect.DeepEqual it treats a NaN as equal to NaN, anywhere in
// the elements of a slice, otherwise an unmodified slice with NaN would count as changed every time it's set back.
func sameContents(recorded interface{}, current interface{}) bool {
	if reflect.DeepEqual(recorded, current) {
		return true
	}
	return equalNaN(reflect.ValueOf(recorded), reflect.ValueOf(current))
}

// equalNaN is reflect.DeepEqual for the kinds that can hold a NaN by value: floats, complex numbers, arrays,
// slices, structs and interfaces. A pointer, map or other kind that isn't DeepEqual is reported as different.
func equalNaN(a, b reflect.Value) bool {
	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}
	if a.Type() != b.Type() {
		return false
	}
	// fields that aren't exported can't be passed to DeepEqual, so they're compared by kind below
	if a.CanInterface() && b.CanInterface() && reflect.DeepEqual(a.Interface(), b.Interface()) {
		return true
	}
	switch a.Kind() {
	case reflect.Float32, reflect.Float64:
		return a.Float() == b.Float() || (math.IsNaN(a.Float()) && math.IsNaN(b.Float()))
	case reflect.Complex64, reflect.Complex128:
		x, y := a.Complex(), b.Complex()
		return (real(x) == real(y) || (math.IsNaN(real(x)) && math.IsNaN(real(y)))) &&
			(imag(x) == imag(y) || (math.IsNaN(imag(x)) && math.IsNaN(imag(y))))
	case reflect.Slice, reflect.Array:
		if a.Kind() == reflect.Slice && (a.IsNil() != b.IsNil() || a.Len() != b.Len()) {
			return false
		}
		for index := 0; index < a.Len(); index++ {
			if !equalNaN(a.Index(index), b.Index(index)) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for index := 0; index < a.NumField(); index++ {
			if !equalNaN(a.Field(index), b.Field(index)) {
				return false
			}
		}
		return true
	case reflect.Interface:
		return a.IsNil() == b.IsNil() && (a.IsNil() || equalNaN(a.Elem(), b.Elem()))
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return a.Uint() == b.Uint()
	case reflect.String:
		return a.String() == b.String()
	}
	return false
}

func (i *InMemoryBackingStore) Enumerate() map[string]interface{} {
	items := make(map[string]interface{})
	if i == nil || i.store == nil {
		return items
	}

	for k, v := range i.store {
		if !i.GetReturnOnlyChangedValues() || i.changedValues[k] { // change flag not set or object changed
			items[k] = v
		}
	}

	return items
}

func (i *InMemoryBackingStore) EnumerateKeysForValuesChangedToNil() []string {
	keys := make([]string, 0)
	if i == nil || i.store == nil {
		return keys
	}
	for k, v := range i.store {
		valueOfV := reflect.ValueOf(v)
		kind := valueOfV.Kind()
		if i.changedValues[k] && (v == nil || (kind == reflect.Ptr || kind == reflect.Slice || kind == reflect.Map) && valueOfV.IsNil()) {
			keys = append(keys, k)
		}
	}

	return keys
}

func (i *InMemoryBackingStore) Subscribe(callback BackingStoreSubscriber) string {
	if i == nil || i.subscribers == nil {
		return ""
	}
	id := uuid.New().String()
	i.subscribers[id] = callback
	return id
}

func (i *InMemoryBackingStore) SubscribeWithId(callback BackingStoreSubscriber, subscriptionId string) error {
	if i == nil || i.subscribers == nil {
		return errors.New("backing store is nil")
	}
	subscriptionId = strings.TrimSpace(subscriptionId)
	if subscriptionId == "" {
		return errors.New("subscriptionId cannot be an empty string")
	}

	i.subscribers[subscriptionId] = callback

	return nil
}

func (i *InMemoryBackingStore) Unsubscribe(subscriptionId string) error {
	if i == nil || i.subscribers == nil {
		return nil
	}
	subscriptionId = strings.TrimSpace(subscriptionId)
	if subscriptionId == "" {
		return errors.New("subscriptionId cannot be an empty string")
	}

	delete(i.subscribers, subscriptionId)

	return nil
}

func (i *InMemoryBackingStore) Clear() {
	if i == nil || i.store == nil {
		return
	}
	if len(i.store) > 0 {
		i.changeCount++
	}
	for k := range i.store {
		delete(i.store, k)
		delete(i.changedValues, k) // changed values must be an element in the store
		delete(i.storedContents, k)
	}
}

func (i *InMemoryBackingStore) GetInitializationCompleted() bool {
	if i == nil {
		return false
	}
	return i.initializationCompleted
}

func (i *InMemoryBackingStore) SetInitializationCompleted(val bool) {
	if i == nil {
		return
	}
	i.initializationCompleted = val
}

func (i *InMemoryBackingStore) GetReturnOnlyChangedValues() bool {
	if i == nil {
		return false
	}
	return i.returnOnlyChangedValues
}

func (i *InMemoryBackingStore) SetReturnOnlyChangedValues(val bool) {
	if i == nil {
		return
	}
	i.returnOnlyChangedValues = val
}
