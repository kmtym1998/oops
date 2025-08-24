package oopszap

import (
	"time"

	"github.com/samber/oops"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	ReplaceAttr func(string) (bool, any) = nil // optional attribute replacer function
)

// OopsObjectMarshaler wraps oops.OopsError to implement zapcore.ObjectMarshaler
type OopsObjectMarshaler struct {
	oops.OopsError
	replaceAttr func(string) (bool, any) // optional attribute replacer function
}

// NewOopsObjectMarshaler creates a new OopsObjectMarshaler from an OopsError
func NewOopsObjectMarshaler(err oops.OopsError) *OopsObjectMarshaler {
	return &OopsObjectMarshaler{
		OopsError: err,
	}
}

// MarshalLogObject implements zapcore.ObjectMarshaler interface for structured logging with zap.
// This method converts the OopsError to zapcore.ObjectEncoder fields, providing rich context
// that can be queried and analyzed in log aggregation systems.
func (o *OopsObjectMarshaler) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	for k, v := range o.ToMap() {
		if k == "" || v == nil {
			continue
		}

		// Handle custom attribute replacement
		if o.replaceAttr != nil {
			if shouldReplace, replaced := o.replaceAttr(k); shouldReplace {
				enc.AddReflected(k, replaced)
				continue
			}
		}

		switch typed := v.(type) {
		case string:
			enc.AddString(k, typed)
		case int:
			enc.AddInt(k, typed)
		case int64:
			enc.AddInt64(k, typed)
		case int32:
			enc.AddInt32(k, typed)
		case int16:
			enc.AddInt16(k, typed)
		case int8:
			enc.AddInt8(k, typed)
		case uint:
			enc.AddUint(k, typed)
		case uint64:
			enc.AddUint64(k, typed)
		case uint32:
			enc.AddUint32(k, typed)
		case uint16:
			enc.AddUint16(k, typed)
		case uint8:
			enc.AddUint8(k, typed)
		case uintptr:
			enc.AddUintptr(k, typed)
		case float64:
			enc.AddFloat64(k, typed)
		case float32:
			enc.AddFloat32(k, typed)
		case bool:
			enc.AddBool(k, typed)
		case complex128:
			enc.AddComplex128(k, typed)
		case complex64:
			enc.AddComplex64(k, typed)
		case []byte:
			enc.AddBinary(k, typed)
		case time.Duration:
			enc.AddDuration(k, typed)
		case time.Time:
			enc.AddTime(k, typed)
		default:
			enc.AddReflected(k, v)
		}
	}

	return nil
}

// OopsError creates zap.Fields
func OopsError(key string, err error) zap.Field {
	oe, ok := oops.AsOops(err)
	if !ok {
		return zap.String(key, err.Error())
	}

	return zap.Any(key, NewOopsObjectMarshaler(oe))
}
