package logger

import (
	"context"
	"log/slog"
)

// MaskingHandler wraps an slog.Handler to provide sensitive data masking
type MaskingHandler struct {
	handler    slog.Handler
	maskConfig *MaskConfig
}

// NewMaskingHandler creates a new masking handler
func NewMaskingHandler(handler slog.Handler, config *MaskConfig) *MaskingHandler {
	if config == nil {
		config = DefaultMaskConfig
	}
	
	return &MaskingHandler{
		handler:    handler,
		maskConfig: config,
	}
}

// Enabled reports whether the handler handles records at the given level
func (h *MaskingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

// Handle handles the Record, masking sensitive data before passing to underlying handler
func (h *MaskingHandler) Handle(ctx context.Context, record slog.Record) error {
	// Create a new record with masked attributes
	maskedRecord := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	
	// Process each attribute and mask sensitive ones
	record.Attrs(func(attr slog.Attr) bool {
		maskedAttr := h.maskAttribute(attr)
		maskedRecord.AddAttrs(maskedAttr)
		return true
	})
	
	return h.handler.Handle(ctx, maskedRecord)
}

// WithAttrs returns a new Handler whose attributes consist of both the receiver's
// attributes and the arguments
func (h *MaskingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	maskedAttrs := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		maskedAttrs[i] = h.maskAttribute(attr)
	}
	
	return &MaskingHandler{
		handler:    h.handler.WithAttrs(maskedAttrs),
		maskConfig: h.maskConfig,
	}
}

// WithGroup returns a new Handler with the given group appended to the receiver's
// existing groups
func (h *MaskingHandler) WithGroup(name string) slog.Handler {
	return &MaskingHandler{
		handler:    h.handler.WithGroup(name),
		maskConfig: h.maskConfig,
	}
}

// maskAttribute masks sensitive data in a slog.Attr
func (h *MaskingHandler) maskAttribute(attr slog.Attr) slog.Attr {
	key := attr.Key
	
	// Check if the key is sensitive
	if isSensitiveField(key, h.maskConfig.SensitiveFields) {
		return slog.Attr{
			Key:   key,
			Value: slog.StringValue(h.getMaskString()),
		}
	}
	
	// Handle different value types
	switch attr.Value.Kind() {
	case slog.KindString:
		// Apply pattern-based masking to string values
		originalStr := attr.Value.String()
		maskedStr := maskString(originalStr, h.maskConfig)
		if maskedStr != originalStr {
			return slog.Attr{
				Key:   key,
				Value: slog.StringValue(maskedStr),
			}
		}
		
	case slog.KindGroup:
		// Recursively mask group attributes
		groupAttrs := attr.Value.Group()
		maskedGroupAttrs := make([]slog.Attr, len(groupAttrs))
		for i, groupAttr := range groupAttrs {
			maskedGroupAttrs[i] = h.maskAttribute(groupAttr)
		}
		return slog.Attr{
			Key:   key,
			Value: slog.GroupValue(maskedGroupAttrs...),
		}
		
	case slog.KindAny:
		// Handle complex types by masking them
		anyValue := attr.Value.Any()
		maskedValue := maskValue(anyValue, h.maskConfig)
		return slog.Attr{
			Key:   key,
			Value: slog.AnyValue(maskedValue),
		}
	}
	
	// Return original attribute if no masking needed
	return attr
}

// getMaskString returns the mask string based on configuration
func (h *MaskingHandler) getMaskString() string {
	if h.maskConfig == nil {
		return "********"
	}
	
	maskStr := ""
	for i := 0; i < h.maskConfig.MaskLength; i++ {
		maskStr += h.maskConfig.MaskChar
	}
	return maskStr
}