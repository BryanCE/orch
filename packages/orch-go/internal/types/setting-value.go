package types

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// SettingValue is what a setting holds, one variant per SettingKind. The kinds that carry an open JSON
// shape (sinks, models, compaction, lineup, list) hold it as the JSON tree it is.
type SettingValue interface {
	settingValue()
}

// UnsetValue is a setting that holds nothing: absent, or null where the kind takes none.
type UnsetValue struct{}

// BooleanValue is the value of a boolean setting.
type BooleanValue bool

// NumberValue is the value of a number setting.
type NumberValue float64

// ChoiceValue is the one choice a choice setting holds.
type ChoiceValue string

// MultiValue is the choices a multi setting holds.
type MultiValue []string

// TextValue is the value of a text setting.
type TextValue string

// PromptValue is the value of a prompt setting.
type PromptValue string

// SignerValue is the value of the signer row.
type SignerValue string

// SinksValue is the notify sinks, as the entries the file holds.
type SinksValue struct{ Tree *schema.Value }

// ModelsValue is a models setting's JSON.
type ModelsValue struct{ Tree *schema.Value }

// CompactionValue is the compaction table's JSON.
type CompactionValue struct{ Tree *schema.Value }

// LineupValue is the council lineup's JSON.
type LineupValue struct{ Tree *schema.Value }

// ListValue is a list or object setting's JSON.
type ListValue struct{ Tree *schema.Value }

func (UnsetValue) settingValue()      {}
func (BooleanValue) settingValue()    {}
func (NumberValue) settingValue()     {}
func (ChoiceValue) settingValue()     {}
func (MultiValue) settingValue()      {}
func (TextValue) settingValue()       {}
func (PromptValue) settingValue()     {}
func (SignerValue) settingValue()     {}
func (SinksValue) settingValue()      {}
func (ModelsValue) settingValue()     {}
func (CompactionValue) settingValue() {}
func (LineupValue) settingValue()     {}
func (ListValue) settingValue()       {}

// MarshalJSON writes nothing as null.
func (UnsetValue) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// MarshalJSON writes the sinks as the JSON they hold.
func (v SinksValue) MarshalJSON() ([]byte, error) { return schema.Encode(v.Tree), nil }

// MarshalJSON writes the models as the JSON they hold.
func (v ModelsValue) MarshalJSON() ([]byte, error) { return schema.Encode(v.Tree), nil }

// MarshalJSON writes the table as the JSON it holds.
func (v CompactionValue) MarshalJSON() ([]byte, error) { return schema.Encode(v.Tree), nil }

// MarshalJSON writes the lineup as the JSON it holds.
func (v LineupValue) MarshalJSON() ([]byte, error) { return schema.Encode(v.Tree), nil }

// MarshalJSON writes the list as the JSON it holds.
func (v ListValue) MarshalJSON() ([]byte, error) { return schema.Encode(v.Tree), nil }

// SettingValueTree is a setting value as the JSON tree it is written as.
func SettingValueTree(value SettingValue) (*schema.Value, error) {
	if tree, ok := buildScalarValueTree(value); ok {
		return tree, nil
	}
	if tree, ok := buildHeldValueTree(value); ok {
		return tree, nil
	}
	return nil, fmt.Errorf("unknown setting value %T", value)
}

// buildScalarValueTree is the JSON tree of a scalar setting value, false for any other value.
func buildScalarValueTree(value SettingValue) (*schema.Value, bool) {
	switch held := value.(type) {
	case UnsetValue:
		return &schema.Value{Kind: schema.Null}, true
	case BooleanValue:
		return &schema.Value{Kind: schema.Bool, Bool: bool(held)}, true
	case NumberValue:
		return &schema.Value{Kind: schema.Number, Num: float64(held)}, true
	case ChoiceValue:
		return &schema.Value{Kind: schema.String, Str: string(held)}, true
	case TextValue:
		return &schema.Value{Kind: schema.String, Str: string(held)}, true
	case PromptValue:
		return &schema.Value{Kind: schema.String, Str: string(held)}, true
	case SignerValue:
		return &schema.Value{Kind: schema.String, Str: string(held)}, true
	case MultiValue:
		return TextTree(held), true
	case SinksValue, ModelsValue, CompactionValue, LineupValue, ListValue:
		return nil, false
	}
	return nil, false
}

// buildHeldValueTree is the JSON tree a value holds for the kinds that carry an open JSON shape, false for any
// other value.
func buildHeldValueTree(value SettingValue) (*schema.Value, bool) {
	switch held := value.(type) {
	case SinksValue:
		return held.Tree, true
	case ModelsValue:
		return held.Tree, true
	case CompactionValue:
		return held.Tree, true
	case LineupValue:
		return held.Tree, true
	case ListValue:
		return held.Tree, true
	case UnsetValue, BooleanValue, NumberValue, ChoiceValue, MultiValue, TextValue, PromptValue, SignerValue:
		return nil, false
	}
	return nil, false
}

// marshalSettingValue writes a setting value as JSON.
func marshalSettingValue(value SettingValue) ([]byte, error) {
	tree, err := SettingValueTree(value)
	if err != nil {
		return nil, err
	}
	return schema.Encode(tree), nil
}

// SettingValueOf reads a JSON tree as the value of a setting of the kind. Null is no value for any kind.
func SettingValueOf(kind SettingKindName, tree *schema.Value) (SettingValue, error) {
	if tree == nil || tree.Kind == schema.Null {
		return UnsetValue{}, nil
	}
	if reader, ok := scalarReaderOf(kind); ok {
		if tree.Kind == reader.kind {
			return reader.read(tree), nil
		}
		return nil, fmt.Errorf("a %s setting cannot hold %s", kind, schema.Encode(tree))
	}
	return readStructuredValue(kind, tree)
}

// scalarReader reads the JSON tree of a scalar setting: the JSON kind the tree must be, and the value it makes.
type scalarReader struct {
	kind schema.Kind
	read func(tree *schema.Value) SettingValue
}

// scalarReaderOf is the reader of a scalar setting kind, false for any other kind.
func scalarReaderOf(kind SettingKindName) (scalarReader, bool) {
	switch kind {
	case SettingKindBoolean:
		return scalarReader{schema.Bool, func(tree *schema.Value) SettingValue { return BooleanValue(tree.Bool) }}, true
	case SettingKindNumber:
		return scalarReader{schema.Number, func(tree *schema.Value) SettingValue { return NumberValue(tree.Num) }}, true
	case SettingKindChoice:
		return scalarReader{schema.String, func(tree *schema.Value) SettingValue { return ChoiceValue(tree.Str) }}, true
	case SettingKindText:
		return scalarReader{schema.String, func(tree *schema.Value) SettingValue { return TextValue(tree.Str) }}, true
	case SettingKindPrompt:
		return scalarReader{schema.String, func(tree *schema.Value) SettingValue { return PromptValue(tree.Str) }}, true
	case SettingKindSigner:
		return scalarReader{schema.String, func(tree *schema.Value) SettingValue { return SignerValue(tree.Str) }}, true
	case SettingKindMulti, SettingKindSinks, SettingKindModels, SettingKindCompaction, SettingKindLineup, SettingKindList:
		return scalarReader{}, false
	}
	return scalarReader{}, false
}

// readStructuredValue reads a non-null JSON tree as the value of a setting of a kind that is not scalar.
func readStructuredValue(kind SettingKindName, tree *schema.Value) (SettingValue, error) {
	switch kind {
	case SettingKindMulti:
		if texts, ok := TreeTexts(tree); ok {
			return MultiValue(texts), nil
		}
		return nil, fmt.Errorf("a %s setting cannot hold %s", kind, schema.Encode(tree))
	case SettingKindSinks:
		return SinksValue{Tree: tree}, nil
	case SettingKindModels:
		return ModelsValue{Tree: tree}, nil
	case SettingKindCompaction:
		return CompactionValue{Tree: tree}, nil
	case SettingKindLineup:
		return LineupValue{Tree: tree}, nil
	case SettingKindList:
		return ListValue{Tree: tree}, nil
	case SettingKindBoolean, SettingKindNumber, SettingKindChoice, SettingKindPrompt, SettingKindSigner, SettingKindText:
		return nil, fmt.Errorf("unknown setting kind %q", kind)
	}
	return nil, fmt.Errorf("unknown setting kind %q", kind)
}

// TreeTexts reads a JSON array of strings, false for any other shape.
func TreeTexts(tree *schema.Value) ([]string, bool) {
	if tree == nil || tree.Kind != schema.Array {
		return nil, false
	}
	texts := make([]string, 0, len(tree.Items))
	for _, item := range tree.Items {
		if item.Kind != schema.String {
			return nil, false
		}
		texts = append(texts, item.Str)
	}
	return texts, true
}

// DecodeSettingValue reads JSON as the value of a setting of the kind.
func DecodeSettingValue(kind SettingKindName, raw []byte) (SettingValue, error) {
	if len(raw) == 0 {
		return UnsetValue{}, nil
	}
	tree, err := schema.Decode(raw)
	if err != nil {
		return nil, err
	}
	return SettingValueOf(kind, tree)
}

// kindsByKey are the kinds of the settings a list of rows declares.
func kindsByKey(rows []EditorSetting) map[string]SettingKindName {
	kinds := make(map[string]SettingKindName, len(rows))
	for _, row := range rows {
		kinds[row.Spec.Key] = row.Spec.Type.Kind
	}
	return kinds
}

// rawWrite is a pending write as it is written, before its value has a kind.
type rawWrite struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

func decodeWrites(rows []EditorSetting, raw []rawWrite) ([]PendingWrite, error) {
	kinds := kindsByKey(rows)
	writes := make([]PendingWrite, 0, len(raw))
	for _, write := range raw {
		kind, declared := kinds[write.Key]
		if !declared {
			return nil, fmt.Errorf("pending write for %q, which no row declares", write.Key)
		}
		value, err := DecodeSettingValue(kind, write.Value)
		if err != nil {
			return nil, err
		}
		writes = append(writes, PendingWrite{Key: write.Key, Value: value})
	}
	return writes, nil
}

// rawRow is a row as it is written, before its value has a kind.
type rawRow[S any] struct {
	Spec   S               `json:"spec"`
	Value  json.RawMessage `json:"value"`
	Source struct {
		Kind      string          `json:"kind"`
		Overrides json.RawMessage `json:"overrides"`
	} `json:"source"`
	AgentWritable bool `json:"agentWritable"`
}

// values reads the row's value and the value it overrides as the kind holds them. No overrides is nil.
func (r rawRow[S]) values(kind SettingKindName) (SettingValue, SettingValue, error) {
	held, err := DecodeSettingValue(kind, r.Value)
	if err != nil {
		return nil, nil, err
	}
	if len(r.Source.Overrides) == 0 {
		return held, nil, nil
	}
	replaced, err := DecodeSettingValue(kind, r.Source.Overrides)
	return held, replaced, err
}

// DecodeRow reads a row's JSON: its spec, and its value and override as the spec's kind holds them.
func DecodeRow[S any](data []byte, kindOf func(S) SettingKindName) (S, SettingValue, RowSource, bool, error) {
	var raw rawRow[S]
	if err := json.Unmarshal(data, &raw); err != nil {
		return raw.Spec, nil, RowSource{}, false, err
	}
	value, overrides, err := raw.values(kindOf(raw.Spec))
	return raw.Spec, value, RowSource{Kind: raw.Source.Kind, Overrides: overrides}, raw.AgentWritable, err
}

// UnmarshalJSON reads a row, its value and the value it overrides as its declared kind holds them.
func (s *EditorSetting) UnmarshalJSON(data []byte) error {
	spec, value, source, writable, err := DecodeRow(data, func(spec SettingSpec) SettingKindName { return spec.Type.Kind })
	if err != nil {
		return err
	}
	*s = EditorSetting{Spec: spec, Value: value, Source: source, AgentWritable: writable}
	return nil
}

// editorFields are the fields every editor state holds, as they are written.
type editorFields struct {
	Mode          string                 `json:"mode"`
	Settings      []EditorSetting        `json:"settings"`
	FocusedIndex  int64                  `json:"focusedIndex"`
	Focused       *EditorSetting         `json:"focused"`
	Draft         json.RawMessage        `json:"draft"`
	PendingWrites []rawWrite             `json:"pendingWrites"`
	Reason        orchd.Optional[string] `json:"reason"`
}

// decodeEditor reads the fields every editor state holds: its rows, the draft of the focused one, and the pending writes.
func decodeEditor(data []byte) (editorFields, SettingValue, []PendingWrite, error) {
	var fields editorFields
	if err := json.Unmarshal(data, &fields); err != nil {
		return fields, nil, nil, err
	}
	writes, err := decodeWrites(fields.Settings, fields.PendingWrites)
	if err != nil {
		return fields, nil, nil, err
	}
	var draft SettingValue
	if fields.Focused != nil && len(fields.Draft) > 0 {
		if draft, err = DecodeSettingValue(fields.Focused.Spec.Type.Kind, fields.Draft); err != nil {
			return fields, nil, nil, err
		}
	}
	return fields, draft, writes, nil
}

// UnmarshalJSON reads the pending writes as their rows' kinds hold them.
func (s *BrowsingState) UnmarshalJSON(data []byte) error {
	var state EditorState
	if err := state.UnmarshalJSON(data); err != nil {
		return err
	}
	*s = BrowsingState{Mode: state.Mode, Settings: state.Settings, FocusedIndex: state.FocusedIndex, PendingWrites: state.PendingWrites, Reason: state.Reason}
	return nil
}

// UnmarshalJSON reads the draft and the pending writes as their rows' kinds hold them.
func (s *EditingState) UnmarshalJSON(data []byte) error {
	fields, draft, writes, err := decodeEditor(data)
	if err != nil {
		return err
	}
	focused := EditorSetting{}
	if fields.Focused != nil {
		focused = *fields.Focused
	}
	if draft == nil {
		draft = UnsetValue{}
	}
	*s = EditingState{Mode: fields.Mode, Settings: fields.Settings, FocusedIndex: fields.FocusedIndex, Focused: focused, Draft: draft, PendingWrites: writes, Reason: fields.Reason}
	return nil
}

// UnmarshalJSON reads the draft and the pending writes as their rows' kinds hold them.
func (s *EditorState) UnmarshalJSON(data []byte) error {
	fields, draft, writes, err := decodeEditor(data)
	if err != nil {
		return err
	}
	*s = EditorState{Mode: fields.Mode, Settings: fields.Settings, FocusedIndex: fields.FocusedIndex, Focused: fields.Focused, Draft: draft, PendingWrites: writes, Reason: fields.Reason}
	return nil
}

// CommitAction is the action that commits a value to the focused row.
func CommitAction(value SettingValue) (EditorAction, error) {
	encoded, err := marshalSettingValue(value)
	if err != nil {
		return EditorAction{}, err
	}
	return EditorAction{Type: "commit", Value: encoded}, nil
}

// CompactionValueOf is the compaction table as a setting value, its keys in alphabetical order.
func CompactionValueOf(table CompactionTable) CompactionValue {
	tree := &schema.Value{Kind: schema.Object}
	for _, harness := range slices.Sorted(maps.Keys(table)) {
		models := &schema.Value{Kind: schema.Object}
		for _, model := range slices.Sorted(maps.Keys(table[harness])) {
			models.Set(model, &schema.Value{Kind: schema.Number, Num: table[harness][model]})
		}
		tree.Set(harness, models)
	}
	return CompactionValue{Tree: tree}
}

// LineupValueOf is the council lineup as a setting value, its keys in alphabetical order.
func LineupValueOf(lineup map[string][]string) LineupValue {
	tree := &schema.Value{Kind: schema.Object}
	for _, harness := range slices.Sorted(maps.Keys(lineup)) {
		tree.Set(harness, TextTree(lineup[harness]))
	}
	return LineupValue{Tree: tree}
}

// TextTree is a JSON array of strings.
func TextTree(texts []string) *schema.Value {
	list := &schema.Value{Kind: schema.Array, Items: make([]*schema.Value, 0, len(texts))}
	for _, text := range texts {
		list.Items = append(list.Items, &schema.Value{Kind: schema.String, Str: text})
	}
	return list
}

// TextListValue is a list setting that holds texts.
func TextListValue(texts []string) ListValue { return ListValue{Tree: TextTree(texts)} }
