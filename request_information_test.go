package abstractions

import (
	"context"
	neturl "net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/microsoft/kiota-abstractions-go/store"

	"github.com/microsoft/kiota-abstractions-go/internal"
	s "github.com/microsoft/kiota-abstractions-go/serialization"
	assert "github.com/stretchr/testify/assert"
)

type QueryParameters struct {
	Count          *bool
	Expand         []string
	ExpandAny      []any
	Filter         *string
	Orderby        []string
	Search         *string
	Select_escaped []string
	Skip           *int32
	Top            *int32
	Status         *internal.PersonStatus  `uriparametername:"status"`
	Statuses       []internal.PersonStatus `uriparametername:"statuses"`
	Id             *uuid.UUID
}

type numericQueryParameters struct {
	Limit  *int64   `uriparametername:"limit"`
	Offset *int32   `uriparametername:"offset"`
	Ratio  *float64 `uriparametername:"ratio"`
}

func TestItAddsStringQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := "somefilter"
	queryParameters := QueryParameters{
		Filter: &value,
	}
	requestInformation.AddQueryParameters(queryParameters)

	assert.Equal(t, value, requestInformation.QueryParameters["Filter"])
	assert.Nil(t, requestInformation.QueryParametersAny["Filter"])
}

func TestItAddsBoolQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := true
	queryParameters := QueryParameters{
		Count: &value,
	}
	requestInformation.AddQueryParameters(queryParameters)
	assert.Equal(t, "true", requestInformation.QueryParameters["Count"])
	assert.Nil(t, requestInformation.QueryParametersAny["Count"])
}

func TestItAddsIntQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := int32(42)
	queryParameters := QueryParameters{
		Top: &value,
	}
	requestInformation.AddQueryParameters(queryParameters)
	assert.Equal(t, "42", requestInformation.QueryParameters["Top"])
	assert.Nil(t, requestInformation.QueryParametersAny["Top"])
}

func TestItAddsInt64QueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := int64(42)
	queryParameters := numericQueryParameters{
		Limit: &value,
	}
	requestInformation.AddQueryParameters(queryParameters)
	assert.Equal(t, int64(42), requestInformation.QueryParametersAny["limit"])
}

func TestItAddsFloat64QueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := 1.5
	queryParameters := numericQueryParameters{
		Ratio: &value,
	}
	requestInformation.AddQueryParameters(queryParameters)
	assert.Equal(t, 1.5, requestInformation.QueryParametersAny["ratio"])
}

func TestItSetsScalarNumericQueryParameters(t *testing.T) {
	limit, offset, ratio := int64(10), int32(20), 1.5
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/items{?limit*,offset*,ratio*}"
	requestInformation.AddQueryParameters(numericQueryParameters{
		Limit:  &limit,
		Offset: &offset,
		Ratio:  &ratio,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/items?limit=10&offset=20&ratio=1.5", resultUri.String())
}

func TestItDoesNotSetNilNumericQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/items{?limit*}"
	requestInformation.AddQueryParameters(numericQueryParameters{})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/items", resultUri.String())
}

func TestItAddsStringArrayQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := []string{"somefilter", "someotherfilter"}
	queryParameters := QueryParameters{
		Expand: value,
	}
	requestInformation.AddQueryParameters(queryParameters)
	assert.Equal(t, "somefilter,someotherfilter", requestInformation.QueryParameters["Expand"])
	assert.Equal(t, []any{"somefilter", "someotherfilter"}, requestInformation.QueryParametersAny["Expand"])
}

func TestItAddsAnyArrayQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	value := []any{"somefilter", "someotherfilter"}
	queryParameters := QueryParameters{
		ExpandAny: value,
	}
	requestInformation.AddQueryParameters(queryParameters)
	assert.Empty(t, requestInformation.QueryParameters["ExpandAny"])
	assert.Equal(t, []any{"somefilter", "someotherfilter"}, requestInformation.QueryParametersAny["ExpandAny"])
}

func TestItSetsTheRawURL(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.PathParameters[raw_url_key] = "https://example.com/raw"
	requestInformation.UrlTemplate = "https://example.com/templated{?select}"
	requestInformation.AddQueryParameters(QueryParameters{
		Select_escaped: []string{"somefield", "somefield2"},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "https://example.com/raw", uri.String())
	assert.Equal(t, 0, len(requestInformation.QueryParameters))
	assert.Equal(t, 0, len(requestInformation.QueryParametersAny))
}

type getQueryParameters struct {
	Count          *bool      `uriparametername:"%24count"`
	Expand         []string   `uriparametername:"%24expand"`
	Select_escaped []string   `uriparametername:"%24select"`
	Filter         *string    `uriparametername:"%24filter"`
	Orderby        []string   `uriparametername:"%24orderby"`
	Search         *string    `uriparametername:"%24search"`
	Number         []int64    `uriparametername:"%24number"`
	Id             *uuid.UUID `uriparametername:"id"`
}

func TestItSetsUUIDQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/users{?id}"
	value := uuid.MustParse("95E943B8-52D5-4228-902D-61D65792CED7")
	requestInformation.AddQueryParameters(getQueryParameters{
		Id: &value,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/users?id=95e943b8-52d5-4228-902d-61d65792ced7", resultUri.String())
}

func TestItSetsUUIDPathParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/users/{id}"
	value := uuid.MustParse("95E943B8-52D5-4228-902D-61D65792CED7")
	requestInformation.PathParametersAny["id"] = &value
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/users/95e943b8-52d5-4228-902d-61d65792ced7", resultUri.String())
}

func TestItSetsScalarNumericPathParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/items/{limit}/{offset}/{ratio}"
	limit := int64(10)
	offset := int32(20)
	ratio := 1.5
	requestInformation.PathParametersAny["limit"] = &limit
	requestInformation.PathParametersAny["offset"] = &offset
	requestInformation.PathParametersAny["ratio"] = &ratio
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/items/10/20/1.5", resultUri.String())
}

func TestItSetsNumberArrayQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/me{?%24number}"
	requestInformation.AddQueryParameters(getQueryParameters{
		Number: []int64{1, 2, 4},
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/me?%24number=1,2,4", resultUri.String())
}

func TestItSetsSelectAndCountQueryParameters(t *testing.T) {
	value := true
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/me{?%24select,%24count}"
	requestInformation.AddQueryParameters(getQueryParameters{
		Select_escaped: []string{"id", "displayName"},
		Count:          &value,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/me?%24select=id,displayName&%24count=true", resultUri.String())
}

func TestItDoesNotSetEmptySelectQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/me{?%24select}"
	requestInformation.AddQueryParameters(getQueryParameters{
		Select_escaped: []string{},
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/me", resultUri.String())
}

func TestItDoesNotSetEmptySearchQueryParameters(t *testing.T) {
	emptyString := ""
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/me{?%24search}"
	requestInformation.AddQueryParameters(getQueryParameters{
		Search: &emptyString,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/me?%24search=", resultUri.String())
}

func TestItSetsPathParametersOfDateTimeOffsetType(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/getDirectRoutingCalls(fromDateTime='{fromDateTime}',toDateTime='{toDateTime}')"

	fromDateTime := time.Date(2022, 8, 1, 20, 34, 58, 0, time.UTC)
	toDateTime := time.Date(2022, 8, 2, 20, 34, 58, 0, time.UTC)

	requestInformation.PathParameters["fromDateTime"] = fromDateTime.Format(time.RFC3339)
	requestInformation.PathParameters["toDateTime"] = toDateTime.Format(time.RFC3339)

	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Contains(t, resultUri.String(), "fromDateTime='2022-08-01T20%3A34%3A58Z'")
	assert.Contains(t, resultUri.String(), "toDateTime='2022-08-02T20%3A34%3A58Z'")
}

func TestItErrorsWhenBaseUrlNotSet(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"

	_, err := requestInformation.GetUri()
	assert.NotNil(t, err)
}

func TestItBuildsUrlOnProvidedBaseUrl(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/users", resultUri.String())
}

func TestItSetsEnumValueInQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?status}"

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	status := internal.ACTIVE
	requestInformation.AddQueryParameters(QueryParameters{
		Status: &status,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/users?status=active", resultUri.String())
}

func TestItSetsEnumValuesInQueryParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?statuses}"

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	statuses := make([]internal.PersonStatus, 2)
	statuses[0] = internal.ACTIVE
	statuses[1] = internal.SUSPENDED
	requestInformation.AddQueryParameters(QueryParameters{
		Statuses: statuses,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/users?statuses=active,suspended", resultUri.String())
}

func TestItSetsEnumValueInPathParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/{status}"

	status := internal.ACTIVE
	requestInformation.PathParameters["baseurl"] = "http://localhost"
	requestInformation.PathParametersAny["status"] = &status

	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/active", resultUri.String())
}

func TestItSetsEnumValuesInPathParameters(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/{statuses}"

	statuses := make([]internal.PersonStatus, 2)
	statuses[0] = internal.ACTIVE
	statuses[1] = internal.SUSPENDED
	requestInformation.PathParameters["baseurl"] = "http://localhost"
	requestInformation.PathParametersAny["statuses"] = statuses

	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/active,suspended", resultUri.String())
}

func prepareNormalizedStdTest(arrayValues any, singleValue any, referenceArray any, referenceValue any) *RequestInformation {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/array/{arrayValues}/single/{singleValue}/referenceArray/{referenceArray}/referenceValue/{referenceValue}"

	requestInformation.PathParameters["baseurl"] = "http://localhost"
	requestInformation.PathParametersAny["arrayValues"] = arrayValues
	requestInformation.PathParametersAny["singleValue"] = singleValue
	requestInformation.PathParametersAny["referenceArray"] = referenceArray
	requestInformation.PathParametersAny["referenceValue"] = referenceValue

	return requestInformation
}

func TestItNormalizesOnStandardizedTimeParams(t *testing.T) {
	arrayValues := []time.Time{
		time.Date(2022, 8, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 8, 2, 0, 0, 0, 0, time.UTC),
	}

	singleValue := time.Date(2022, 8, 1, 0, 0, 0, 0, time.UTC)

	time1 := time.Date(2022, 8, 1, 0, 0, 0, 0, time.UTC)
	time2 := time.Date(2022, 8, 2, 0, 0, 0, 0, time.UTC)
	referenceArray := []*time.Time{
		&time1,
		&time2,
	}

	referenceValue := &time1

	requestInformation := prepareNormalizedStdTest(arrayValues, singleValue, referenceArray, referenceValue)
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/array/2022-08-01T00%3A00%3A00Z,2022-08-02T00%3A00%3A00Z/single/2022-08-01T00%3A00%3A00Z/referenceArray/2022-08-01T00%3A00%3A00Z,2022-08-02T00%3A00%3A00Z/referenceValue/2022-08-01T00%3A00%3A00Z", resultUri.String())

}

func TestItSkipsNilEntriesInTimeSlicePathParameters(t *testing.T) {
	time1 := time.Date(2022, 8, 1, 0, 0, 0, 0, time.UTC)

	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/array/{values}"
	requestInformation.PathParametersAny["values"] = []*time.Time{nil, &time1}

	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/array/2022-08-01T00%3A00%3A00Z", resultUri.String())
}

func TestItPreservesFractionalSecondsInTimeParams(t *testing.T) {
	time1 := time.Date(2022, 8, 1, 20, 34, 58, 123456789, time.UTC)
	time2 := time.Date(2022, 8, 2, 20, 34, 58, 500000000, time.UTC)

	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/{single}/{reference}{?since,times*}"
	requestInformation.PathParametersAny["single"] = time1
	requestInformation.PathParametersAny["reference"] = &time2
	requestInformation.AddQueryParameters(struct {
		Since *time.Time  `uriparametername:"since"`
		Times []time.Time `uriparametername:"times"`
	}{
		Since: &time1,
		Times: []time.Time{time1, time2},
	})

	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/2022-08-01T20%3A34%3A58.123456789Z/2022-08-02T20%3A34%3A58.5Z?since=2022-08-01T20%3A34%3A58.123456789Z&times=2022-08-01T20%3A34%3A58.123456789Z&times=2022-08-02T20%3A34%3A58.5Z", resultUri.String())
}

func TestItNormalizesOnStandardizedDurationParams(t *testing.T) {
	duration := s.NewDuration(0, 0, 1, 1, 0, 0, 0)
	duration1 := s.NewDuration(0, 0, 1, 2, 0, 0, 0)
	arrayValues := []s.ISODuration{
		*duration,
		*duration1,
	}

	value := s.NewDuration(0, 0, 2, 1, 0, 0, 0)
	singleValue := *value

	duration3 := s.NewDuration(0, 0, 1, 2, 0, 0, 0)
	referenceArray := []*s.ISODuration{
		duration3,
	}

	referenceValue := s.NewDuration(0, 0, 1, 1, 0, 0, 0)

	requestInformation := prepareNormalizedStdTest(arrayValues, singleValue, referenceArray, referenceValue)
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/array/P1DT1H,P1DT2H/single/P2DT1H/referenceArray/P1DT2H/referenceValue/P1DT1H", resultUri.String())
}

func TestItNormalizesOnStandardizedTimeOnlyParams(t *testing.T) {
	time1, err := s.ParseTimeOnly("16:20:21.000")
	assert.Nil(t, err)
	arrayValues := []s.TimeOnly{
		*time1,
	}

	value, err := s.ParseTimeOnly("16:20:21.000")
	assert.Nil(t, err)
	singleValue := *value

	time2, err := s.ParseTimeOnly("16:20:21.000")
	assert.Nil(t, err)
	referenceArray := []*s.TimeOnly{
		time2,
	}

	referenceValue, err := s.ParseTimeOnly("16:20:21.000")
	assert.Nil(t, err)

	requestInformation := prepareNormalizedStdTest(arrayValues, singleValue, referenceArray, referenceValue)
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/array/16%3A20%3A21/single/16%3A20%3A21/referenceArray/16%3A20%3A21/referenceValue/16%3A20%3A21", resultUri.String())
}

func TestItNormalizesOnStandardizedDateOnlyParams(t *testing.T) {
	dateOnly := s.NewDateOnly(time.Date(2020, 1, 4, 0, 0, 0, 0, time.UTC))
	arrayValues := []s.DateOnly{
		*dateOnly,
	}

	date1 := s.NewDateOnly(time.Date(2020, 1, 4, 0, 0, 0, 0, time.UTC))
	singleValue := *date1

	referenceArray := []*s.DateOnly{
		s.NewDateOnly(time.Date(2020, 1, 4, 0, 0, 0, 0, time.UTC)),
	}

	referenceValue := s.NewDateOnly(time.Date(2020, 1, 4, 0, 0, 0, 0, time.UTC))

	requestInformation := prepareNormalizedStdTest(arrayValues, singleValue, referenceArray, referenceValue)
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/array/2020-01-04/single/2020-01-04/referenceArray/2020-01-04/referenceValue/2020-01-04", resultUri.String())
}

func TestItSetsExplodedQueryParameters(t *testing.T) {
	value := true
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/me{?%24select*}"
	requestInformation.AddQueryParameters(getQueryParameters{
		Select_escaped: []string{"id", "displayName"},
		Count:          &value,
	})
	resultUri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "http://localhost/me?%24select=id&%24select=displayName", resultUri.String())
}

func TestItSetsContentFromParsable(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"
	requestInformation.Method = POST

	callsCounter := make(map[string]int)
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: &internal.MockSerializer{
				CallsCounter: callsCounter,
			},
		},
	}

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	record := internal.CallRecord{}
	err := requestInformation.SetContentFromParsable(context.Background(), requestAdapter, "application/json", &record)
	assert.Nil(t, err)
	assert.Equal(t, 1, callsCounter["WriteObjectValue"])
	assert.Equal(t, 0, callsCounter["WriteCollectionOfObjectValues"])
}
func TestItSetsContentFromParsableCollection(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"
	requestInformation.Method = POST

	callsCounter := make(map[string]int)
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: &internal.MockSerializer{
				CallsCounter: callsCounter,
			},
		},
	}

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	record := internal.CallRecord{}
	err := requestInformation.SetContentFromParsableCollection(context.Background(), requestAdapter, "application/json", []s.Parsable{&record})
	assert.Nil(t, err)
	assert.Equal(t, 0, callsCounter["WriteObjectValue"])
	assert.Equal(t, 1, callsCounter["WriteCollectionOfObjectValues"])
}
func TestItSetsContentFromScalarCollection(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"
	requestInformation.Method = POST

	callsCounter := make(map[string]int)
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: &internal.MockSerializer{
				CallsCounter: callsCounter,
			},
		},
	}

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	vals := []any{"foo"}
	err := requestInformation.SetContentFromScalarCollection(context.Background(), requestAdapter, "application/json", vals)
	assert.Nil(t, err)
	assert.Equal(t, 0, callsCounter["WriteStringValue"])
	assert.Equal(t, 1, callsCounter["WriteCollectionOfStringValues"])
}

func TestItSetsContentFromScalar(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"
	requestInformation.Method = POST

	callsCounter := make(map[string]int)
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: &internal.MockSerializer{
				CallsCounter: callsCounter,
			},
		},
	}

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	value := "foo"
	err := requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", &value)
	assert.Nil(t, err)
	assert.Equal(t, 1, callsCounter["WriteStringValue"])
	assert.Equal(t, 0, callsCounter["WriteCollectionOfStringValues"])
}

func TestItSetsTheBoundaryOnMultipartBody(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users{?%24count}"
	requestInformation.Method = POST

	callsCounter := make(map[string]int)
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: &internal.MockSerializer{
				CallsCounter: callsCounter,
			},
		},
	}

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	multipartBody := NewMultipartBody()
	err := requestInformation.SetContentFromParsable(context.Background(), requestAdapter, "multipart/form-data", multipartBody)
	assert.Nil(t, err)
	contentTypeHeader := requestInformation.Headers.Get("Content-Type")
	assert.NotNil(t, contentTypeHeader)
	contentTypeHeaderValue := contentTypeHeader[0]
	assert.Equal(t, "multipart/form-data; boundary="+multipartBody.GetBoundary(), contentTypeHeaderValue)
}

type MockRequestAdapter struct {
	SerializationWriterFactory s.SerializationWriterFactory
}

func (r *MockRequestAdapter) Send(context context.Context, requestInfo *RequestInformation, constructor s.ParsableFactory, errorMappings ErrorMappings) (s.Parsable, error) {
	return nil, nil
}
func (r *MockRequestAdapter) SendEnum(context context.Context, requestInfo *RequestInformation, parser s.EnumFactory, errorMappings ErrorMappings) (any, error) {
	return nil, nil
}
func (r *MockRequestAdapter) SendCollection(context context.Context, requestInfo *RequestInformation, constructor s.ParsableFactory, errorMappings ErrorMappings) ([]s.Parsable, error) {
	return nil, nil
}
func (r *MockRequestAdapter) SendEnumCollection(context context.Context, requestInfo *RequestInformation, parser s.EnumFactory, errorMappings ErrorMappings) ([]any, error) {
	return nil, nil
}
func (r *MockRequestAdapter) SendPrimitive(context context.Context, requestInfo *RequestInformation, typeName string, errorMappings ErrorMappings) (any, error) {
	return nil, nil
}
func (r *MockRequestAdapter) SendPrimitiveCollection(context context.Context, requestInfo *RequestInformation, typeName string, errorMappings ErrorMappings) ([]any, error) {
	return nil, nil
}
func (r *MockRequestAdapter) SendNoContent(context context.Context, requestInfo *RequestInformation, errorMappings ErrorMappings) error {
	return nil
}
func (r *MockRequestAdapter) ConvertToNativeRequest(context context.Context, requestInfo *RequestInformation) (any, error) {
	return nil, nil
}
func (r *MockRequestAdapter) GetSerializationWriterFactory() s.SerializationWriterFactory {
	return r.SerializationWriterFactory
}
func (r *MockRequestAdapter) EnableBackingStore(factory store.BackingStoreFactory) {
}
func (r *MockRequestAdapter) SetBaseUrl(baseUrl string) {
}
func (r *MockRequestAdapter) GetBaseUrl() string {
	return ""
}

type MapQueryParameters struct {
	Query map[string]*string `uriparametername:"query"`
}

func strPtr(s string) *string { return &s }

func TestItExpandsMapQueryParameterAsIndividualKeyValuePairs(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(MapQueryParameters{
		Query: map[string]*string{
			"filter": strPtr("equals(published,true)"),
			"sort":   strPtr("-createdAt"),
		},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	uriStr := uri.String()
	assert.Contains(t, uriStr, "?")
	assert.Contains(t, uriStr, "filter=equals%28published%2Ctrue%29")
	assert.Contains(t, uriStr, "sort=-createdAt")
}

func TestItOmitsNilValuesInMapQueryParameter(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(MapQueryParameters{
		Query: map[string]*string{
			"include": strPtr("author"),
			"exclude": nil,
		},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	uriStr := uri.String()
	assert.Contains(t, uriStr, "include=author")
	assert.NotContains(t, uriStr, "exclude")
}

func TestItIncludesEmptyStringValueInMapQueryParameter(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(MapQueryParameters{
		Query: map[string]*string{
			"search": strPtr(""),
		},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.Contains(t, uri.String(), "search=")
}

func TestItProducesNoQueryStringForEmptyMap(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(MapQueryParameters{
		Query: map[string]*string{},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.NotContains(t, uri.String(), "?")
}

func TestItProducesNoQueryStringForAllNilMap(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(MapQueryParameters{
		Query: map[string]*string{
			"a": nil,
			"b": nil,
		},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	assert.NotContains(t, uri.String(), "?")
}

func TestItMixesMapAndScalarQueryParameters(t *testing.T) {
	type MixedQueryParameters struct {
		Query map[string]*string `uriparametername:"query"`
		Top   *int32             `uriparametername:"top"`
	}
	top := int32(5)
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*,top}"
	requestInformation.AddQueryParameters(MixedQueryParameters{
		Query: map[string]*string{"filter": strPtr("active")},
		Top:   &top,
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	uriStr := uri.String()
	assert.Contains(t, uriStr, "filter=active")
	assert.Contains(t, uriStr, "top=5")
}

func TestItExpandsMapStringQueryParameter(t *testing.T) {
	type StringMapQueryParameters struct {
		Query map[string]string `uriparametername:"query"`
	}
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(StringMapQueryParameters{
		Query: map[string]string{
			"filter": "equals(published,true)",
			"sort":   "-createdAt",
		},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	uriStr := uri.String()
	assert.Contains(t, uriStr, "filter=equals%28published%2Ctrue%29")
	assert.Contains(t, uriStr, "sort=-createdAt")
}

func TestItOmitsNilSanitizedValuesInMapAnyQueryParameter(t *testing.T) {
	type AnyMapQueryParameters struct {
		Query map[string]any `uriparametername:"query"`
	}
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "http://localhost/articles{?query*}"
	requestInformation.AddQueryParameters(AnyMapQueryParameters{
		Query: map[string]any{
			"include": "author",
			"empty":   []*time.Time{},
			"nilVal":  nil,
		},
	})
	uri, err := requestInformation.GetUri()
	assert.Nil(t, err)
	uriStr := uri.String()
	assert.Equal(t, "http://localhost/articles?include=author", uriStr)
}
func TestRequestInformationNilGuardsAndOptionHandling(t *testing.T) {
	var nilReq *RequestInformation
	nilReq.AddRequestOptions([]RequestOption{NewRequestHandlerOption()})
	assert.Empty(t, nilReq.GetRequestOptions())
	nilReq.SetStreamContentAndContentType([]byte("test"), "text/plain")

	req := NewRequestInformation()
	req.AddRequestOptions(nil)
	req.AddRequestOptions([]RequestOption{nil, NewRequestHandlerOption()})
	options := req.GetRequestOptions()
	assert.Equal(t, 1, len(options))

	reqWithoutHeaders := &RequestInformation{}
	reqWithoutHeaders.SetStreamContentAndContentType([]byte("stream-bytes"), "application/json")
	assert.NotNil(t, reqWithoutHeaders.Headers)
	assert.Equal(t, "application/json", reqWithoutHeaders.Headers.Get("Content-Type")[0])
	assert.Equal(t, []byte("stream-bytes"), reqWithoutHeaders.Content)
}

func TestApiErrorNilGuards(t *testing.T) {
	var nilErr *ApiError
	assert.Empty(t, nilErr.Error())
	assert.Nil(t, nilErr.GetResponseHeaders())
	assert.Equal(t, 0, nilErr.GetStatusCode())
	nilErr.SetResponseHeaders(NewResponseHeaders())
	nilErr.SetStatusCode(500)

	apiErr := NewApiError()
	assert.Equal(t, "error status code received from the API", apiErr.Error())
	apiErr.Message = "Custom error"
	assert.Equal(t, "Custom error", apiErr.Error())
}

func TestRequestInformationNilReceiverGuards(t *testing.T) {
	var nilRequest *RequestInformation

	assert.NotPanics(t, func() {
		uri, err := nilRequest.GetUri()
		assert.EqualError(t, err, "request is nil")
		assert.Nil(t, uri)

		nilRequest.SetUri(neturl.URL{})
		nilRequest.SetStreamContent([]byte{1, 2, 3})
		nilRequest.SetStreamContentAndContentType([]byte{1, 2, 3}, "application/octet-stream")

		err = nilRequest.SetContentFromParsable(context.Background(), nil, "application/json", nil)
		assert.EqualError(t, err, "request is nil")

		err = nilRequest.SetContentFromParsableCollection(context.Background(), nil, "application/json", nil)
		assert.EqualError(t, err, "request is nil")

		err = nilRequest.SetContentFromScalar(context.Background(), nil, "application/json", "val")
		assert.EqualError(t, err, "request is nil")

		err = nilRequest.SetContentFromScalarCollection(context.Background(), nil, "application/json", []interface{}{"val"})
		assert.EqualError(t, err, "request is nil")
	})
}

func TestSetContentFromScalarDirectValueTypesAndByteArray(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users"
	requestInformation.Method = POST
	requestInformation.PathParameters["baseurl"] = "http://localhost"

	callsCounter := make(map[string]int)
	mockSerializer := &internal.MockSerializer{
		CallsCounter: callsCounter,
	}
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: mockSerializer,
		},
	}

	testCases := []struct {
		name          string
		input         any
		expectedCall  string
		expectedValue any
	}{
		{"direct string", "hello world", "WriteStringValue", "hello world"},
		{"pointer string", ptr("hello pointer"), "WriteStringValue", "hello pointer"},
		{"direct bool", true, "WriteBoolValue", true},
		{"pointer bool", ptr(true), "WriteBoolValue", true},
		{"direct byte", byte(42), "WriteByteValue", byte(42)},
		{"pointer byte", ptr(byte(42)), "WriteByteValue", byte(42)},
		{"direct []byte", []byte{1, 2, 3}, "WriteByteArrayValue", []byte{1, 2, 3}},
		{"pointer []byte", &[]byte{4, 5, 6}, "WriteByteArrayValue", []byte{4, 5, 6}},
		{"direct int8", int8(8), "WriteInt8Value", int8(8)},
		{"pointer int8", ptr(int8(8)), "WriteInt8Value", int8(8)},
		{"direct int32", int32(32), "WriteInt32Value", int32(32)},
		{"pointer int32", ptr(int32(32)), "WriteInt32Value", int32(32)},
		{"direct int64", int64(64), "WriteInt64Value", int64(64)},
		{"pointer int64", ptr(int64(64)), "WriteInt64Value", int64(64)},
		{"direct int", int(42), "WriteInt64Value", int64(42)},
		{"pointer int", ptr(int(42)), "WriteInt64Value", int64(42)},
		{"nil pointer int", (*int)(nil), "WriteInt64Value", nil},
		{"direct float32", float32(3.14), "WriteFloat32Value", float32(3.14)},
		{"pointer float32", ptr(float32(3.14)), "WriteFloat32Value", float32(3.14)},
		{"direct float64", float64(6.28), "WriteFloat64Value", float64(6.28)},
		{"pointer float64", ptr(float64(6.28)), "WriteFloat64Value", float64(6.28)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			callsCounter[tc.expectedCall] = 0
			mockSerializer.LastWritten = nil

			err := requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", tc.input)
			assert.NoError(t, err)
			assert.Equal(t, 1, callsCounter[tc.expectedCall], "expected %s to be called once", tc.expectedCall)
			assert.Equal(t, tc.expectedValue, mockSerializer.LastWritten, "forwarded value mismatch for %s", tc.name)
		})
	}

	// Test UUID
	testUUID := uuid.New()
	callsCounter["WriteUUIDValue"] = 0
	mockSerializer.LastWritten = nil
	err := requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", testUUID)
	assert.NoError(t, err)
	assert.Equal(t, 1, callsCounter["WriteUUIDValue"])
	assert.Equal(t, testUUID, mockSerializer.LastWritten)

	// Test Time
	testTime := time.Now().UTC().Truncate(time.Second)
	callsCounter["WriteTimeValue"] = 0
	mockSerializer.LastWritten = nil
	err = requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", testTime)
	assert.NoError(t, err)
	assert.Equal(t, 1, callsCounter["WriteTimeValue"])
	assert.Equal(t, testTime, mockSerializer.LastWritten)

	// Test ISODuration
	testDur, _ := s.ParseISODuration("PT1H")
	callsCounter["WriteISODurationValue"] = 0
	mockSerializer.LastWritten = nil
	err = requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", *testDur)
	assert.NoError(t, err)
	assert.Equal(t, 1, callsCounter["WriteISODurationValue"])
	assert.Equal(t, *testDur, mockSerializer.LastWritten)

	// Test DateOnly
	testDate, _ := s.ParseDateOnly("2026-10-23")
	callsCounter["WriteDateOnlyValue"] = 0
	mockSerializer.LastWritten = nil
	err = requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", *testDate)
	assert.NoError(t, err)
	assert.Equal(t, 1, callsCounter["WriteDateOnlyValue"])
	assert.Equal(t, *testDate, mockSerializer.LastWritten)

	// Test TimeOnly
	testTimeOnly, _ := s.ParseTimeOnly("12:30:00")
	callsCounter["WriteTimeOnlyValue"] = 0
	mockSerializer.LastWritten = nil
	err = requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", *testTimeOnly)
	assert.NoError(t, err)
	assert.Equal(t, 1, callsCounter["WriteTimeOnlyValue"])
	assert.Equal(t, *testTimeOnly, mockSerializer.LastWritten)

	// Unsupported type returns error
	err = requestInformation.SetContentFromScalar(context.Background(), requestAdapter, "application/json", struct{}{})
	assert.Error(t, err)
}

func ptr[T any](v T) *T {
	return &v
}

type mockTestRequestOption struct {
	key string
}

func (m mockTestRequestOption) GetKey() RequestOptionKey {
	return RequestOptionKey{Key: m.key}
}

func TestAddQueryParametersPointerAndNilSafety(t *testing.T) {
	// Pointer to struct
	requestInformation := NewRequestInformation()
	filter := "testfilter"
	qp := &QueryParameters{
		Filter: &filter,
	}
	assert.NotPanics(t, func() {
		requestInformation.AddQueryParameters(qp)
	})
	assert.Equal(t, filter, requestInformation.QueryParameters["Filter"])

	// Pointer to pointer to struct
	requestInformation2 := NewRequestInformation()
	qp2 := &qp
	assert.NotPanics(t, func() {
		requestInformation2.AddQueryParameters(qp2)
	})
	assert.Equal(t, filter, requestInformation2.QueryParameters["Filter"])

	// Typed nil pointer
	requestInformation3 := NewRequestInformation()
	var nilQP *QueryParameters
	assert.NotPanics(t, func() {
		requestInformation3.AddQueryParameters(nilQP)
	})
	assert.Empty(t, requestInformation3.QueryParameters)

	// Non-struct types
	assert.NotPanics(t, func() {
		requestInformation.AddQueryParameters("not-a-struct")
		requestInformation.AddQueryParameters(123)
		requestInformation.AddQueryParameters(nil)
	})

	// Uninitialized (nil) QueryParameters maps on RequestInformation
	rawReq := &RequestInformation{}
	assert.NotPanics(t, func() {
		rawReq.AddQueryParameters(QueryParameters{Filter: &filter})
	})
	assert.Equal(t, filter, rawReq.QueryParameters["Filter"])

	// Struct with unexported fields
	type paramsWithUnexported struct {
		Exported   *string `uriparametername:"exported"`
		unexported *string
	}
	exportedVal := "exportedVal"
	unexportedVal := "unexportedVal"
	reqUnexp := NewRequestInformation()
	assert.NotPanics(t, func() {
		reqUnexp.AddQueryParameters(&paramsWithUnexported{
			Exported:   &exportedVal,
			unexported: &unexportedVal,
		})
	})
	assert.Equal(t, exportedVal, reqUnexp.QueryParameters["exported"])
}

func TestRemoveRequestOptions(t *testing.T) {
	opt1 := mockTestRequestOption{key: "Option1"}
	opt2 := mockTestRequestOption{key: "Option2"}
	opt3 := mockTestRequestOption{key: "Option3"}

	req := NewRequestInformation()
	req.AddRequestOptions([]RequestOption{opt1, opt2, opt3})
	assert.Equal(t, 3, len(req.GetRequestOptions()))

	// Remove single option
	req.RemoveRequestOptions(opt1)
	opts := req.GetRequestOptions()
	assert.Equal(t, 2, len(opts))
	for _, o := range opts {
		assert.NotEqual(t, "Option1", o.GetKey().Key)
	}

	// Remove multiple options including untyped nil and typed nil
	var typedNilOpt *mockTestRequestOption
	assert.NotPanics(t, func() {
		req.RemoveRequestOptions(opt2, nil, typedNilOpt, opt3)
	})
	assert.Empty(t, req.GetRequestOptions())

	// Typed nil option in AddRequestOptions and RemoveRequestOptions should not panic
	assert.NotPanics(t, func() {
		req.AddRequestOptions([]RequestOption{typedNilOpt})
		req.RemoveRequestOptions(typedNilOpt)
	})
	assert.Empty(t, req.GetRequestOptions())

	// Remove non-existent option
	req.RemoveRequestOptions(opt1)
	assert.Empty(t, req.GetRequestOptions())

	// Nil receiver and uninitialized options map
	var nilReq *RequestInformation
	assert.NotPanics(t, func() {
		nilReq.RemoveRequestOptions(opt1)
	})

	emptyReq := &RequestInformation{}
	assert.NotPanics(t, func() {
		emptyReq.RemoveRequestOptions(opt1)
	})
}

func TestCastItemNilPointerSliceSafety(t *testing.T) {
	req := NewRequestInformation()
	req.UrlTemplate = "http://localhost/dates{?dates*}"

	d1, err := s.ParseDateOnly("2026-01-01")
	assert.NoError(t, err)
	d2, err := s.ParseDateOnly("2026-01-02")
	assert.NoError(t, err)

	// Slice of DateOnly pointers containing nil
	req.QueryParametersAny["dates"] = []*s.DateOnly{d1, nil, d2}
	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "http://localhost/dates?dates=2026-01-01&dates=2026-01-02", uri.String())

	// Slice of DateOnly pointers containing only nil
	reqAllNil := NewRequestInformation()
	reqAllNil.UrlTemplate = "http://localhost/dates{?dates*}"
	reqAllNil.QueryParametersAny["dates"] = []*s.DateOnly{nil, nil}
	uriAllNil, err := reqAllNil.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "http://localhost/dates", uriAllNil.String())

	// Slice of TimeOnly pointers containing nil
	t1, err := s.ParseTimeOnly("10:00:00")
	assert.NoError(t, err)
	reqTime := NewRequestInformation()
	reqTime.UrlTemplate = "http://localhost/times{?times*}"
	reqTime.QueryParametersAny["times"] = []*s.TimeOnly{t1, nil}
	uriTime, err := reqTime.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "http://localhost/times?times=10%3A00%3A00", uriTime.String())
}


func TestSetUriClearsPathParametersAny(t *testing.T) {
	req := NewRequestInformation()
	req.PathParameters["param1"] = "val1"
	req.PathParametersAny["param2"] = 123
	req.QueryParameters["q1"] = "test"
	req.QueryParametersAny["q2"] = true

	targetUrl, err := neturl.Parse("https://example.com/target")
	assert.NoError(t, err)

	req.SetUri(*targetUrl)

	assert.Equal(t, "https://example.com/target", req.uri.String())
	assert.Empty(t, req.PathParameters)
	assert.Empty(t, req.PathParametersAny)
	assert.Empty(t, req.QueryParameters)
	assert.Empty(t, req.QueryParametersAny)
}

func TestItSetsTheRawURLFromPathParametersAny(t *testing.T) {
	req := NewRequestInformation()
	req.PathParametersAny[raw_url_key] = "https://example.com/raw"
	req.UrlTemplate = "https://example.com/templated{?select}"
	req.AddQueryParameters(QueryParameters{
		Select_escaped: []string{"somefield", "somefield2"},
	})

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com/raw", uri.String())
	assert.Empty(t, req.PathParameters)
	assert.Empty(t, req.PathParametersAny)
	assert.Empty(t, req.QueryParameters)
	assert.Empty(t, req.QueryParametersAny)
}

func TestItSetsTheRawURLFromPathParametersAnyPointer(t *testing.T) {
	req := NewRequestInformation()
	raw := "https://example.com/raw"
	req.PathParametersAny[raw_url_key] = &raw
	req.UrlTemplate = "https://example.com/templated{?select}"

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com/raw", uri.String())
	assert.Empty(t, req.PathParametersAny)
}

func TestGetUriWithOnlyPathParametersAnyInitialized(t *testing.T) {
	req := &RequestInformation{
		UrlTemplate:        "https://example.com/{user}",
		PathParametersAny:  map[string]any{"user": "alice"},
		QueryParameters:    make(map[string]string),
		QueryParametersAny: make(map[string]any),
	}

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com/alice", uri.String())
}

func TestGetSerializationWriterTypedNilSafety(t *testing.T) {
	req := NewRequestInformation()

	// 1. typed nil request adapter
	var nilAdapter *MockRequestAdapter
	err := req.SetContentFromParsable(context.Background(), nilAdapter, "application/json", &dummyParsable{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "requestAdapter cannot be nil")

	// 2. typed nil serialization writer factory
	var nilFactory *errorMockSerializerFactory
	adapterWithNilFactory := &MockRequestAdapter{
		SerializationWriterFactory: nilFactory,
	}
	err = req.SetContentFromParsable(context.Background(), adapterWithNilFactory, "application/json", &dummyParsable{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "factory cannot be nil")
}

func TestItSetsContentFromScalarCollectionInt(t *testing.T) {
	requestInformation := NewRequestInformation()
	requestInformation.UrlTemplate = "{+baseurl}/users"
	requestInformation.Method = POST

	callsCounter := make(map[string]int)
	requestAdapter := &MockRequestAdapter{
		SerializationWriterFactory: &internal.MockSerializerFactory{
			SerializationWriter: &internal.MockSerializer{
				CallsCounter: callsCounter,
			},
		},
	}

	requestInformation.PathParameters["baseurl"] = "http://localhost"

	vals := []any{10, 20, 30}
	err := requestInformation.SetContentFromScalarCollection(context.Background(), requestAdapter, "application/json", vals)
	assert.Nil(t, err)
	assert.Equal(t, 1, callsCounter["WriteCollectionOfInt64Values"])
}

func TestItAddsDirectStringBoolAndInt32QueryParameters(t *testing.T) {
	type directScalarParams struct {
		Search string `uriparametername:"search"`
		Active bool   `uriparametername:"active"`
		Top    int32  `uriparametername:"top"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "https://example.com{?search,active,top}"
	req.AddQueryParameters(directScalarParams{
		Search: "hello",
		Active: true,
		Top:    10,
	})

	assert.Equal(t, "hello", req.QueryParameters["search"])
	assert.Equal(t, "true", req.QueryParameters["active"])
	assert.Equal(t, "10", req.QueryParameters["top"])
	assert.Nil(t, req.QueryParametersAny["search"])
	assert.Nil(t, req.QueryParametersAny["active"])
	assert.Nil(t, req.QueryParametersAny["top"])

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com?search=hello&active=true&top=10", uri.String())
}

func TestItAddsDirectIntegerQueryParameters(t *testing.T) {
	type directIntParams struct {
		I   int    `uriparametername:"i"`
		I8  int8   `uriparametername:"i8"`
		I16 int16  `uriparametername:"i16"`
		I64 int64  `uriparametername:"i64"`
		U   uint   `uriparametername:"u"`
		U8  uint8  `uriparametername:"u8"`
		U16 uint16 `uriparametername:"u16"`
		U32 uint32 `uriparametername:"u32"`
		U64 uint64 `uriparametername:"u64"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "https://example.com{?i,i8,i16,i64}"
	req.AddQueryParameters(directIntParams{
		I:   -1,
		I8:  -8,
		I16: -16,
		I64: 64,
		U:   1,
		U8:  8,
		U16: 16,
		U32: 32,
		U64: 640,
	})

	assert.Equal(t, int(-1), req.QueryParametersAny["i"])
	assert.Equal(t, int8(-8), req.QueryParametersAny["i8"])
	assert.Equal(t, int16(-16), req.QueryParametersAny["i16"])
	assert.Equal(t, int64(64), req.QueryParametersAny["i64"])
	assert.Equal(t, uint(1), req.QueryParametersAny["u"])
	assert.Equal(t, uint8(8), req.QueryParametersAny["u8"])
	assert.Equal(t, uint16(16), req.QueryParametersAny["u16"])
	assert.Equal(t, uint32(32), req.QueryParametersAny["u32"])
	assert.Equal(t, uint64(640), req.QueryParametersAny["u64"])

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com?i=-1&i8=-8&i16=-16&i64=64", uri.String())
}

func TestItAddsDirectFloatQueryParameters(t *testing.T) {
	type directFloatParams struct {
		Ratio32 float32 `uriparametername:"ratio32"`
		Ratio64 float64 `uriparametername:"ratio64"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "https://example.com{?ratio32,ratio64}"
	req.AddQueryParameters(directFloatParams{
		Ratio32: 1.5,
		Ratio64: 3.14,
	})

	assert.Equal(t, float32(1.5), req.QueryParametersAny["ratio32"])
	assert.Equal(t, 3.14, req.QueryParametersAny["ratio64"])

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com?ratio32=1.5&ratio64=3.14", uri.String())
}

func TestItBuildsUriFromMixedDirectScalarQueryParameters(t *testing.T) {
	type mixedDirectQueryParams struct {
		Search string  `uriparametername:"search"`
		Active bool    `uriparametername:"active"`
		Top    int32   `uriparametername:"top"`
		Limit  int64   `uriparametername:"limit"`
		Ratio  float64 `uriparametername:"ratio"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "{+baseurl}/items{?search,active,top,limit,ratio}"
	req.PathParametersAny["baseurl"] = "https://example.com"
	req.AddQueryParameters(mixedDirectQueryParams{
		Search: "hello world",
		Active: true,
		Top:    10,
		Limit:  100,
		Ratio:  3.14,
	})

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com/items?search=hello%20world&active=true&top=10&limit=100&ratio=3.14", uri.String())
}

func TestItAddsZeroValueDirectScalarQueryParameters(t *testing.T) {
	type zeroValueParams struct {
		Search string  `uriparametername:"search"`
		Active bool    `uriparametername:"active"`
		Top    int32   `uriparametername:"top"`
		Limit  int64   `uriparametername:"limit"`
		Ratio  float64 `uriparametername:"ratio"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "https://example.com{?search,active,top,limit,ratio}"
	req.AddQueryParameters(zeroValueParams{})

	val, hasSearch := req.QueryParameters["search"]
	assert.True(t, hasSearch)
	assert.Equal(t, "", val)
	assert.Equal(t, "false", req.QueryParameters["active"])
	assert.Equal(t, "0", req.QueryParameters["top"])
	assert.Equal(t, int64(0), req.QueryParametersAny["limit"])
	assert.Equal(t, float64(0), req.QueryParametersAny["ratio"])

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com?search=&active=false&top=0&limit=0&ratio=0", uri.String())
}

func TestItAddsTemporalScalarQueryParameters(t *testing.T) {
	since := time.Date(2026, 3, 15, 10, 20, 30, 0, time.UTC)
	until := since.Add(2 * time.Hour)
	dateOnly := s.NewDateOnly(time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC))
	timeOnly, err := s.ParseTimeOnly("10:20:30")
	assert.NoError(t, err)
	duration, err := s.ParseISODuration("PT2H")
	assert.NoError(t, err)

	type temporalQueryParams struct {
		Since    time.Time     `uriparametername:"since"`
		Until    *time.Time    `uriparametername:"until"`
		Deleted  *time.Time    `uriparametername:"deleted"`
		Date     s.DateOnly    `uriparametername:"date"`
		Time     s.TimeOnly    `uriparametername:"time"`
		Duration s.ISODuration `uriparametername:"duration"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "https://example.com{?since,until,deleted,date,time,duration}"
	req.AddQueryParameters(temporalQueryParams{
		Since:    since,
		Until:    &until,
		Deleted:  nil,
		Date:     *dateOnly,
		Time:     *timeOnly,
		Duration: *duration,
	})

	assert.Equal(t, "2026-03-15T10:20:30Z", req.QueryParameters["since"])
	assert.Equal(t, "2026-03-15T12:20:30Z", req.QueryParameters["until"])
	_, hasDeleted := req.QueryParameters["deleted"]
	assert.False(t, hasDeleted)
	assert.Equal(t, "2026-03-15", req.QueryParameters["date"])
	assert.Equal(t, "10:20:30", req.QueryParameters["time"])
	assert.Equal(t, "PT2H", req.QueryParameters["duration"])

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Contains(t, uri.String(), "since=2026-03-15T10%3A20%3A30Z")
	assert.Contains(t, uri.String(), "until=2026-03-15T12%3A20%3A30Z")
	assert.Contains(t, uri.String(), "date=2026-03-15")
	assert.Contains(t, uri.String(), "time=10%3A20%3A30")
	assert.Contains(t, uri.String(), "duration=PT2H")
	assert.NotContains(t, uri.String(), "deleted=")
}

func TestItAddsDirectScalarsViaPointerStructAndNamedNumericTypes(t *testing.T) {
	type customLimit int64
	type mixedPointerAndDirectParams struct {
		Filter     string      `uriparametername:"filter"`
		Optional   *string     `uriparametername:"optional"`
		Limit      int64       `uriparametername:"limit"`
		Custom     customLimit `uriparametername:"custom"`
		NilPointer *int64      `uriparametername:"nilPointer"`
	}

	req := NewRequestInformation()
	req.UrlTemplate = "https://example.com{?filter,optional,limit,nilPointer}"
	req.AddQueryParameters(&mixedPointerAndDirectParams{
		Filter:     "enabled",
		Optional:   nil,
		Limit:      25,
		Custom:     customLimit(99),
		NilPointer: nil,
	})

	assert.Equal(t, "enabled", req.QueryParameters["filter"])
	_, hasOptional := req.QueryParameters["optional"]
	assert.False(t, hasOptional)
	assert.Equal(t, int64(25), req.QueryParametersAny["limit"])
	assert.Equal(t, customLimit(99), req.QueryParametersAny["custom"])
	_, hasNilPointer := req.QueryParametersAny["nilPointer"]
	assert.False(t, hasNilPointer)

	uri, err := req.GetUri()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com?filter=enabled&limit=25", uri.String())
}

func TestScalarReplacesCollectionQueryParameter(t *testing.T) {
	request := NewRequestInformation()
	request.UrlTemplate = "https://example.com/items{?fields,limit}"
	request.AddQueryParameters(struct {
		Fields []string `uriparametername:"fields"`
		Limit  int32    `uriparametername:"limit"`
	}{[]string{"name", "size"}, 10})
	request.AddQueryParameters(struct {
		Fields string `uriparametername:"fields"`
	}{"id"})

	uri, err := request.GetUri()
	if assert.NoError(t, err) {
		assert.Equal(t, "id", uri.Query().Get("fields"))
		assert.Equal(t, "10", uri.Query().Get("limit"))
	}
	assert.NotContains(t, request.QueryParametersAny, "fields")
}
