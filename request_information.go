package abstractions

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"reflect"
	"strconv"
	"strings"

	u "net/url"

	"github.com/google/uuid"
	s "github.com/microsoft/kiota-abstractions-go/serialization"
	stduritemplate "github.com/std-uritemplate/std-uritemplate/go/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// RequestInformation represents an abstract HTTP request.
type RequestInformation struct {
	// The HTTP method of the request.
	Method HttpMethod
	uri    *u.URL
	// The Request Headers.
	Headers *RequestHeaders
	// The Query Parameters of the request.
	// Deprecated: use QueryParametersAny instead
	QueryParameters map[string]string
	// The Query Parameters of the request.
	QueryParametersAny map[string]any
	// The Request Body.
	Content []byte
	// The path parameters to use for the URL template when generating the URI.
	// Deprecated: use PathParametersAny instead
	PathParameters map[string]string
	// The path parameters to use for the URL template when generating the URI.
	PathParametersAny map[string]any
	// The Url template for the current request.
	UrlTemplate string
	options     map[string]RequestOption
}

const raw_url_key = "request-raw-url"

// NewRequestInformation creates a new RequestInformation object with default values.
func NewRequestInformation() *RequestInformation {
	return &RequestInformation{
		Headers:            NewRequestHeaders(),
		QueryParameters:    make(map[string]string),
		QueryParametersAny: make(map[string]any),
		options:            make(map[string]RequestOption),
		PathParameters:     make(map[string]string),
		PathParametersAny:  make(map[string]any),
	}
}

// NewRequestInformationWithMethodAndUrlTemplateAndPathParameters creates a new RequestInformation object with the specified method and URL template and path parameters.
func NewRequestInformationWithMethodAndUrlTemplateAndPathParameters(method HttpMethod, urlTemplate string, pathParameters map[string]string) *RequestInformation {
	value := NewRequestInformation()
	value.Method = method
	value.UrlTemplate = urlTemplate
	value.PathParameters = maps.Clone(pathParameters)
	return value
}
func ConfigureRequestInformation[T any](request *RequestInformation, config *RequestConfiguration[T]) {
	if request == nil {
		return
	}
	if config == nil {
		return
	}
	if config.QueryParameters != nil {
		request.AddQueryParameters(*(config.QueryParameters))
	}
	if config.Headers != nil {
		if request.Headers == nil {
			request.Headers = NewRequestHeaders()
		}
		request.Headers.AddAll(config.Headers)
	}
	request.AddRequestOptions(config.Options)
}

// GetUri returns the URI of the request.
func (request *RequestInformation) GetUri() (*u.URL, error) {
	if request == nil {
		return nil, errors.New("request is nil")
	}
	if request.uri != nil {
		return request.uri, nil
	} else if request.UrlTemplate == "" {
		return nil, errors.New("uri cannot be empty")
	} else if request.PathParameters == nil && request.PathParametersAny == nil {
		return nil, errors.New("uri template parameters cannot be nil")
	} else if request.QueryParameters == nil {
		return nil, errors.New("uri query parameters cannot be nil")
	} else if request.QueryParametersAny == nil {
		return nil, errors.New("uri query parameters cannot be nil")
	} else if rawUrl := request.getRawUrl(); rawUrl != "" {
		uri, err := u.Parse(rawUrl)
		if err != nil {
			return nil, err
		}
		request.SetUri(*uri)
		return request.uri, nil
	} else {
		var baseurlExists bool
		if request.PathParameters != nil {
			_, baseurlExists = request.PathParameters["baseurl"]
		}
		if !baseurlExists && request.PathParametersAny != nil {
			_, baseurlExists = request.PathParametersAny["baseurl"]
		}
		if !baseurlExists && strings.Contains(strings.ToLower(request.UrlTemplate), "{+baseurl}") {
			return nil, errors.New("pathParameters must contain a value for \"baseurl\" for the url to be built")
		}

		substitutions := make(map[string]any)
		for key, value := range request.PathParameters {
			substitutions[key] = request.sanitizeValue(value)
		}
		for key, value := range request.PathParametersAny {
			sanitized := request.sanitizeValue(value)
			substitutions[key] = request.normalizeParameters(reflect.ValueOf(sanitized), sanitized, false)
		}
		for key, value := range request.QueryParameters {
			substitutions[key] = request.sanitizeValue(value)
		}
		for key, value := range request.QueryParametersAny {
			substitutions[key] = request.sanitizeValue(value)
		}
		url, err := stduritemplate.Expand(request.UrlTemplate, substitutions)
		if err != nil {
			return nil, err
		}
		uri, err := u.Parse(url)
		return uri, err
	}
}

func castItem[T any, R interface{}](collection []T, mutator func(t T) R) []R {
	if len(collection) > 0 {
		cast := make([]R, 0, len(collection))
		for _, v := range collection {
			if !isNil(v) {
				cast = append(cast, mutator(v))
			}
		}
		if len(cast) > 0 {
			return cast
		}
	}
	return nil
}

func isNil(val any) bool {
	if val == nil {
		return true
	}
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// sanitizeMap converts any map[string]V to map[string]any by applying convert
// to each value. Entries for which convert returns false are omitted, which is
// used to skip nil/undefined values per RFC 6570 §2.3 "undefined" semantics.
func sanitizeMap[V any](m map[string]V, convert func(v V) (any, bool)) map[string]any {
	sanitized := make(map[string]any, len(m))
	for k, v := range m {
		if converted, ok := convert(v); ok {
			sanitized[k] = converted
		}
	}
	return sanitized
}

func (request *RequestInformation) sanitizeValue(value any) any {
	if isNil(value) {
		return nil
	}

	switch v := value.(type) {
	case *time.Time:
		return v.Format(time.RFC3339Nano)
	case time.Time:
		return v.Format(time.RFC3339Nano)
	case []*time.Time:
		return castItem(v, func(t *time.Time) string {
			return t.Format(time.RFC3339Nano)
		})
	case []time.Time:
		return castItem(v, func(t time.Time) string {
			return t.Format(time.RFC3339Nano)
		})
	case *s.ISODuration:
		return v.String()
	case s.ISODuration:
		return v.String()
	case []*s.ISODuration:
		return castItem(v, func(v *s.ISODuration) string {
			return v.String()
		})
	case []s.ISODuration:
		return castItem(v, func(v s.ISODuration) string {
			return v.String()
		})
	case *s.TimeOnly:
		return v.String()
	case s.TimeOnly:
		return v.String()
	case []*s.TimeOnly:
		return castItem(v, func(v *s.TimeOnly) string {
			return v.String()
		})
	case []s.TimeOnly:
		return castItem(v, func(v s.TimeOnly) string {
			return v.String()
		})
	case *s.DateOnly:
		return v.String()
	case s.DateOnly:
		return v.String()
	case []*s.DateOnly:
		return castItem(v, func(v *s.DateOnly) string {
			return v.String()
		})
	case []s.DateOnly:
		return castItem(v, func(v s.DateOnly) string {
			return v.String()
		})
	case map[string]*string:
		// Map-style query parameter (nullable values): drop nil entries per
		// RFC 6570 §2.3 "undefined" semantics; dereference remaining pointers.
		return sanitizeMap(v, func(ptr *string) (any, bool) {
			if ptr == nil {
				return nil, false
			}
			return *ptr, true
		})
	case map[string]string:
		return sanitizeMap(v, func(s string) (any, bool) { return s, true })
	case map[string]any:
		// Re-sanitize in case any values still need conversion (e.g. nil entries).
		return sanitizeMap(v, func(val any) (any, bool) {
			if isNil(val) {
				return nil, false
			}
			sVal := request.sanitizeValue(val)
			if isNil(sVal) {
				return nil, false
			}
			return sVal, true
		})
	}

	return value
}

func (request *RequestInformation) getRawUrl() string {
	if request.PathParameters != nil && request.PathParameters[raw_url_key] != "" {
		return request.PathParameters[raw_url_key]
	}
	if request.PathParametersAny != nil {
		if val, ok := request.PathParametersAny[raw_url_key]; ok {
			if s, ok := val.(string); ok && s != "" {
				return s
			} else if s, ok := val.(*string); ok && s != nil && *s != "" {
				return *s
			}
		}
	}
	return ""
}

// SetUri updates the URI for the request from a raw URL.
func (request *RequestInformation) SetUri(url u.URL) {
	if request == nil {
		return
	}
	request.uri = &url
	for k := range request.PathParameters {
		delete(request.PathParameters, k)
	}
	for k := range request.PathParametersAny {
		delete(request.PathParametersAny, k)
	}
	for k := range request.QueryParameters {
		delete(request.QueryParameters, k)
	}
	for k := range request.QueryParametersAny {
		delete(request.QueryParametersAny, k)
	}
}

// AddRequestOptions adds an option to the request to be read by the middleware infrastructure.
func (request *RequestInformation) AddRequestOptions(options []RequestOption) {
	if request == nil || options == nil {
		return
	}
	if request.options == nil {
		request.options = make(map[string]RequestOption, len(options))
	}
	for _, option := range options {
		if !isNil(option) {
			request.options[option.GetKey().Key] = option
		}
	}
}

// GetRequestOptions returns the options for this request. Options are unique by type. If an option of the same type is added twice, the last one wins.
func (request *RequestInformation) GetRequestOptions() []RequestOption {
	if request == nil || request.options == nil {
		return []RequestOption{}
	}
	result := make([]RequestOption, len(request.options))
	idx := 0
	for _, option := range request.options {
		result[idx] = option
		idx++
	}
	return result
}

// RemoveRequestOptions removes the given options from the request.
func (request *RequestInformation) RemoveRequestOptions(options ...RequestOption) {
	if request == nil || request.options == nil || len(options) == 0 {
		return
	}
	for _, option := range options {
		if !isNil(option) {
			delete(request.options, option.GetKey().Key)
		}
	}
}

const contentTypeHeader = "Content-Type"
const binaryContentType = "application/octet-stream"

// SetStreamContent sets the request body to a binary stream.
// Deprecated: Use SetStreamContentAndContentType instead.
func (request *RequestInformation) SetStreamContent(content []byte) {
	if request == nil {
		return
	}
	request.SetStreamContentAndContentType(content, binaryContentType)
}

// SetStreamContentAndContentType sets the request body to a binary stream with the specified content type.
func (request *RequestInformation) SetStreamContentAndContentType(content []byte, contentType string) {
	if request == nil {
		return
	}
	request.Content = content
	if request.Headers == nil {
		request.Headers = NewRequestHeaders()
	}
	request.Headers.Add(contentTypeHeader, contentType)
}

func (request *RequestInformation) setContentAndContentType(writer s.SerializationWriter, contentType string) error {
	if request == nil {
		return errors.New("request is nil")
	}
	content, err := writer.GetSerializedContent()
	if err != nil {
		return err
	} else if content == nil {
		return errors.New("content cannot be nil")
	}
	request.Content = content
	if request.Headers == nil {
		request.Headers = NewRequestHeaders()
	}
	request.Headers.TryAdd(contentTypeHeader, contentType)
	return nil
}

func (request *RequestInformation) getSerializationWriter(requestAdapter RequestAdapter, contentType string, items ...interface{}) (s.SerializationWriter, error) {
	if contentType == "" {
		return nil, errors.New("content type cannot be empty")
	} else if isNil(requestAdapter) {
		return nil, errors.New("requestAdapter cannot be nil")
	} else if len(items) == 0 {
		return nil, errors.New("items cannot be nil or empty")
	}
	factory := requestAdapter.GetSerializationWriterFactory()
	if isNil(factory) {
		return nil, errors.New("factory cannot be nil")
	}
	writer, err := factory.GetSerializationWriter(contentType)
	if err != nil {
		return nil, err
	} else if isNil(writer) {
		return nil, errors.New("writer cannot be nil")
	} else {
		return writer, nil
	}
}

func (r *RequestInformation) setRequestType(result interface{}, span trace.Span) {
	if result != nil {
		span.SetAttributes(attribute.String("com.microsoft.kiota.request.type", reflect.TypeOf(result).String()))
	}
}

const observabilityTracerName = "github.com/microsoft/kiota-abstractions-go"

// SetContentFromParsable sets the request body from a model with the specified content type.
func (request *RequestInformation) SetContentFromParsable(ctx context.Context, requestAdapter RequestAdapter, contentType string, item s.Parsable) error {
	if request == nil {
		return errors.New("request is nil")
	}
	_, span := otel.GetTracerProvider().Tracer(observabilityTracerName).Start(ctx, "SetContentFromParsable")
	defer span.End()

	writer, err := request.getSerializationWriter(requestAdapter, contentType, item)
	if err != nil {
		span.RecordError(err)
		return err
	}
	defer writer.Close()
	if multipartBody, ok := item.(MultipartBody); ok {
		contentType += "; boundary=" + multipartBody.GetBoundary()
		multipartBody.SetRequestAdapter(requestAdapter)
	}
	request.setRequestType(item, span)
	err = writer.WriteObjectValue("", item)
	if err != nil {
		span.RecordError(err)
		return err
	}
	err = request.setContentAndContentType(writer, contentType)
	if err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}

// SetContentFromParsableCollection sets the request body from a model with the specified content type.
func (request *RequestInformation) SetContentFromParsableCollection(ctx context.Context, requestAdapter RequestAdapter, contentType string, items []s.Parsable) error {
	if request == nil {
		return errors.New("request is nil")
	}
	_, span := otel.GetTracerProvider().Tracer(observabilityTracerName).Start(ctx, "SetContentFromParsableCollection")
	defer span.End()

	writer, err := request.getSerializationWriter(requestAdapter, contentType, items)
	if err != nil {
		span.RecordError(err)
		return err
	}
	defer writer.Close()
	if len(items) > 0 {
		request.setRequestType(items[0], span)
	}
	err = writer.WriteCollectionOfObjectValues("", items)
	if err != nil {
		span.RecordError(err)
		return err
	}
	err = request.setContentAndContentType(writer, contentType)
	if err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}

// SetContentFromScalar sets the request body from a scalar value with the specified content type.
func (request *RequestInformation) SetContentFromScalar(ctx context.Context, requestAdapter RequestAdapter, contentType string, item interface{}) error {
	if request == nil {
		return errors.New("request is nil")
	}
	_, span := otel.GetTracerProvider().Tracer(observabilityTracerName).Start(ctx, "SetContentFromScalar")
	defer span.End()
	writer, err := request.getSerializationWriter(requestAdapter, contentType, item)
	if err != nil {
		span.RecordError(err)
		return err
	}
	defer writer.Close()
	request.setRequestType(item, span)

	if sv, ok := item.(*string); ok {
		err = writer.WriteStringValue("", sv)
	} else if sv, ok := item.(string); ok {
		err = writer.WriteStringValue("", &sv)
	} else if bv, ok := item.(*bool); ok {
		err = writer.WriteBoolValue("", bv)
	} else if bv, ok := item.(bool); ok {
		err = writer.WriteBoolValue("", &bv)
	} else if byv, ok := item.(*byte); ok {
		err = writer.WriteByteValue("", byv)
	} else if byv, ok := item.(byte); ok {
		err = writer.WriteByteValue("", &byv)
	} else if bav, ok := item.([]byte); ok {
		err = writer.WriteByteArrayValue("", bav)
	} else if bav, ok := item.(*[]byte); ok && bav != nil {
		err = writer.WriteByteArrayValue("", *bav)
	} else if i8v, ok := item.(*int8); ok {
		err = writer.WriteInt8Value("", i8v)
	} else if i8v, ok := item.(int8); ok {
		err = writer.WriteInt8Value("", &i8v)
	} else if i32v, ok := item.(*int32); ok {
		err = writer.WriteInt32Value("", i32v)
	} else if i32v, ok := item.(int32); ok {
		err = writer.WriteInt32Value("", &i32v)
	} else if i64v, ok := item.(*int64); ok {
		err = writer.WriteInt64Value("", i64v)
	} else if i64v, ok := item.(int64); ok {
		err = writer.WriteInt64Value("", &i64v)
	} else if iv, ok := item.(*int); ok {
		if iv != nil {
			v64 := int64(*iv)
			err = writer.WriteInt64Value("", &v64)
		} else {
			err = writer.WriteInt64Value("", nil)
		}
	} else if iv, ok := item.(int); ok {
		v64 := int64(iv)
		err = writer.WriteInt64Value("", &v64)
	} else if f32v, ok := item.(*float32); ok {
		err = writer.WriteFloat32Value("", f32v)
	} else if f32v, ok := item.(float32); ok {
		err = writer.WriteFloat32Value("", &f32v)
	} else if f64v, ok := item.(*float64); ok {
		err = writer.WriteFloat64Value("", f64v)
	} else if f64v, ok := item.(float64); ok {
		err = writer.WriteFloat64Value("", &f64v)
	} else if uv, ok := item.(*uuid.UUID); ok {
		err = writer.WriteUUIDValue("", uv)
	} else if uv, ok := item.(uuid.UUID); ok {
		err = writer.WriteUUIDValue("", &uv)
	} else if tv, ok := item.(*time.Time); ok {
		err = writer.WriteTimeValue("", tv)
	} else if tv, ok := item.(time.Time); ok {
		err = writer.WriteTimeValue("", &tv)
	} else if dv, ok := item.(*s.ISODuration); ok {
		err = writer.WriteISODurationValue("", dv)
	} else if dv, ok := item.(s.ISODuration); ok {
		err = writer.WriteISODurationValue("", &dv)
	} else if tov, ok := item.(*s.TimeOnly); ok {
		err = writer.WriteTimeOnlyValue("", tov)
	} else if tov, ok := item.(s.TimeOnly); ok {
		err = writer.WriteTimeOnlyValue("", &tov)
	} else if dov, ok := item.(*s.DateOnly); ok {
		err = writer.WriteDateOnlyValue("", dov)
	} else if dov, ok := item.(s.DateOnly); ok {
		err = writer.WriteDateOnlyValue("", &dov)
	} else {
		err = fmt.Errorf("encountered an unknown type during scalar serialization: %T", item)
	}
	if err != nil {
		span.RecordError(err)
		return err
	}
	err = request.setContentAndContentType(writer, contentType)
	if err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}

// SetContentFromScalarCollection sets the request body from a scalar value with the specified content type.
func (request *RequestInformation) SetContentFromScalarCollection(ctx context.Context, requestAdapter RequestAdapter, contentType string, items []interface{}) error {
	if request == nil {
		return errors.New("request is nil")
	}
	_, span := otel.GetTracerProvider().Tracer(observabilityTracerName).Start(ctx, "SetContentFromScalarCollection")
	defer span.End()
	writer, err := request.getSerializationWriter(requestAdapter, contentType, items...)
	if err != nil {
		span.RecordError(err)
		return err
	}
	defer writer.Close()
	if len(items) > 0 {
		value := items[0]
		request.setRequestType(value, span)
		if _, ok := value.(string); ok {
			sc := make([]string, len(items))
			for i, v := range items {
				if sv, ok := v.(string); ok {
					sc[i] = sv
				}
			}
			err = writer.WriteCollectionOfStringValues("", sc)
		} else if _, ok := value.(bool); ok {
			bc := make([]bool, len(items))
			for i, v := range items {
				if sv, ok := v.(bool); ok {
					bc[i] = sv
				}
			}
			err = writer.WriteCollectionOfBoolValues("", bc)
		} else if _, ok := value.(byte); ok {
			byc := make([]byte, len(items))
			for i, v := range items {
				if sv, ok := v.(byte); ok {
					byc[i] = sv
				}
			}
			err = writer.WriteCollectionOfByteValues("", byc)
		} else if _, ok := value.(int8); ok {
			i8c := make([]int8, len(items))
			for i, v := range items {
				if sv, ok := v.(int8); ok {
					i8c[i] = sv
				}
			}
			err = writer.WriteCollectionOfInt8Values("", i8c)
		} else if _, ok := value.(int32); ok {
			i32c := make([]int32, len(items))
			for i, v := range items {
				if sv, ok := v.(int32); ok {
					i32c[i] = sv
				}
			}
			err = writer.WriteCollectionOfInt32Values("", i32c)
		} else if _, ok := value.(int64); ok {
			i64c := make([]int64, len(items))
			for i, v := range items {
				if sv, ok := v.(int64); ok {
					i64c[i] = sv
				}
			}
			err = writer.WriteCollectionOfInt64Values("", i64c)
		} else if _, ok := value.(int); ok {
			ic := make([]int64, len(items))
			for i, v := range items {
				if iv, ok := v.(int); ok {
					ic[i] = int64(iv)
				}
			}
			err = writer.WriteCollectionOfInt64Values("", ic)
		} else if _, ok := value.(float32); ok {
			f32c := make([]float32, len(items))
			for i, v := range items {
				if sv, ok := v.(float32); ok {
					f32c[i] = sv
				}
			}
			err = writer.WriteCollectionOfFloat32Values("", f32c)
		} else if _, ok := value.(float64); ok {
			f64c := make([]float64, len(items))
			for i, v := range items {
				if sv, ok := v.(float64); ok {
					f64c[i] = sv
				}
			}
			err = writer.WriteCollectionOfFloat64Values("", f64c)
		} else if _, ok := value.(uuid.UUID); ok {
			uc := make([]uuid.UUID, len(items))
			for i, v := range items {
				if sv, ok := v.(uuid.UUID); ok {
					uc[i] = sv
				}
			}
			err = writer.WriteCollectionOfUUIDValues("", uc)
		} else if _, ok := value.(time.Time); ok {
			tc := make([]time.Time, len(items))
			for i, v := range items {
				if sv, ok := v.(time.Time); ok {
					tc[i] = sv
				}
			}
			err = writer.WriteCollectionOfTimeValues("", tc)
		} else if _, ok := value.(s.ISODuration); ok {
			dc := make([]s.ISODuration, len(items))
			for i, v := range items {
				if sv, ok := v.(s.ISODuration); ok {
					dc[i] = sv
				}
			}
			err = writer.WriteCollectionOfISODurationValues("", dc)
		} else if _, ok := value.(s.TimeOnly); ok {
			toc := make([]s.TimeOnly, len(items))
			for i, v := range items {
				if sv, ok := v.(s.TimeOnly); ok {
					toc[i] = sv
				}
			}
			err = writer.WriteCollectionOfTimeOnlyValues("", toc)
		} else if _, ok := value.(s.DateOnly); ok {
			doc := make([]s.DateOnly, len(items))
			for i, v := range items {
				if sv, ok := v.(s.DateOnly); ok {
					doc[i] = sv
				}
			}
			err = writer.WriteCollectionOfDateOnlyValues("", doc)
		} else {
			err = fmt.Errorf("encountered an unknown type during scalar collection serialization: %T", value)
		}
	}
	if err != nil {
		span.RecordError(err)
		return err
	}
	err = request.setContentAndContentType(writer, contentType)
	if err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}

// AddQueryParameters adds the query parameters to the request by reading the properties from the provided object.
func (request *RequestInformation) AddQueryParameters(source any) {
	if source == nil || request == nil {
		return
	}
	valOfP := reflect.ValueOf(source)
	for valOfP.Kind() == reflect.Pointer {
		if valOfP.IsNil() {
			return
		}
		valOfP = valOfP.Elem()
	}
	if valOfP.Kind() != reflect.Struct {
		return
	}
	fields := valOfP.Type()
	numOfFields := fields.NumField()
	for i := 0; i < numOfFields; i++ {
		field := fields.Field(i)
		fieldName := field.Name
		fieldValue := valOfP.Field(i)
		if !fieldValue.CanInterface() {
			continue
		}
		tagValue := field.Tag.Get("uriparametername")
		if tagValue != "" {
			fieldName = tagValue
		}
		value := request.sanitizeValue(fieldValue.Interface())
		if isNil(value) {
			continue
		}
		if request.QueryParameters == nil {
			request.QueryParameters = make(map[string]string)
		}
		if request.QueryParametersAny == nil {
			request.QueryParametersAny = make(map[string]any)
		}
		valueOfValue := reflect.ValueOf(value)
		if formatted, ok := formatScalarQueryParameter(value); ok {
			// rendered into the deprecated QueryParameters map only; QueryParametersAny is
			// documented to stay empty for string, bool, and int32
			request.QueryParameters[fieldName] = formatted
			delete(request.QueryParametersAny, fieldName)
			continue
		}
		strArr, ok := value.([]string)
		if ok && len(strArr) > 0 {
			// populating both query parameter fields to avoid breaking compatibility with code reading this field
			request.QueryParameters[fieldName] = strings.Join(strArr, ",")

			tmp := make([]any, len(strArr))
			for i, v := range strArr {
				tmp[i] = v
			}
			request.QueryParametersAny[fieldName] = tmp
		}
		if arr, ok := value.([]any); ok && len(arr) > 0 {
			request.QueryParametersAny[fieldName] = arr
		}
		if mapAny, ok := value.(map[string]any); ok {
			request.QueryParametersAny[fieldName] = mapAny
		}
		normalizedValue := request.normalizeParameters(valueOfValue, value, true)
		if normalizedValue != nil {
			request.QueryParametersAny[fieldName] = normalizedValue
		}
	}
}

// Normalize different types to values that can be rendered in an URL:
// enum -> string (name)
// []enum -> []string (containing names)
// []non_interface -> []any (like []int64 -> []any)
// numeric / *numeric -> numeric (like int64 / *int64 -> int64)
func (request *RequestInformation) normalizeParameters(valueOfValue reflect.Value, value any, returnNilIfNotNormalizable bool) any {
	if valueOfValue.Kind() == reflect.Slice && valueOfValue.Len() > 0 {
		//type assertions to "enums" don't work if you don't know the enum type in advance, we need to use reflection
		enumArr := valueOfValue.Slice(0, valueOfValue.Len())
		if _, ok := enumArr.Index(0).Interface().(kiotaEnum); ok {
			// testing the first value is an enum to avoid iterating over the whole array if it's not
			strRepresentations := make([]string, valueOfValue.Len())
			for i := range strRepresentations {
				strRepresentations[i] = enumArr.Index(i).Interface().(kiotaEnum).String()
			}
			return strRepresentations
		} else {
			anySlice := make([]any, valueOfValue.Len())
			for i := range anySlice {
				anySlice[i] = enumArr.Index(i).Interface()
			}
			return anySlice
		}
	} else if enum, ok := value.(kiotaEnum); ok {
		return enum.String()
	} else if numeric, ok := extractNumericValue(valueOfValue); ok {
		return numeric
	}

	if returnNilIfNotNormalizable {
		return nil
	} else {
		return value
	}
}

type kiotaEnum interface {
	String() string
}

// formatScalarQueryParameter formats string, bool, and int32 query parameters
// (both direct values and non-nil pointers) for RequestInformation.QueryParameters,
// keeping QueryParametersAny empty for those types.
func formatScalarQueryParameter(value any) (string, bool) {
	switch v := value.(type) {
	case *string:
		if v != nil {
			return *v, true
		}
	case string:
		return v, true
	case *bool:
		if v != nil {
			return strconv.FormatBool(*v), true
		}
	case bool:
		return strconv.FormatBool(v), true
	case *int32:
		if v != nil {
			return strconv.FormatInt(int64(*v), 10), true
		}
	case int32:
		return strconv.FormatInt(int64(v), 10), true
	}
	return "", false
}

// extractNumericValue unwraps pointer and direct integer or floating-point values
// so normalizeParameters preserves them for URI template expansion.
func extractNumericValue(v reflect.Value) (any, bool) {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return v.Interface(), true
	default:
		return nil, false
	}
}
