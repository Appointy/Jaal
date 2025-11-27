package schemabuilder

import "context"

// DirectiveLocation specifies where a directive can be used per GraphQL spec
type DirectiveLocation string

const (
	DirectiveLocationQuery              DirectiveLocation = "QUERY"
	DirectiveLocationMutation           DirectiveLocation = "MUTATION"
	DirectiveLocationSubscription       DirectiveLocation = "SUBSCRIPTION"
	DirectiveLocationField              DirectiveLocation = "FIELD"
	DirectiveLocationFragmentDefinition DirectiveLocation = "FRAGMENT_DEFINITION"
	DirectiveLocationFragmentSpread     DirectiveLocation = "FRAGMENT_SPREAD"
	DirectiveLocationInlineFragment     DirectiveLocation = "INLINE_FRAGMENT"
	DirectiveLocationObject             DirectiveLocation = "OBJECT"
	DirectiveLocationFieldDefinition    DirectiveLocation = "FIELD_DEFINITION"
	DirectiveLocationArgumentDefinition DirectiveLocation = "ARGUMENT_DEFINITION"
	DirectiveLocationInterface          DirectiveLocation = "INTERFACE"
	DirectiveLocationUnion              DirectiveLocation = "UNION"
	DirectiveLocationEnum               DirectiveLocation = "ENUM"
	DirectiveLocationEnumValue          DirectiveLocation = "ENUM_VALUE"
	DirectiveLocationInputObject        DirectiveLocation = "INPUT_OBJECT"
	DirectiveLocationInputFieldDef      DirectiveLocation = "INPUT_FIELD_DEFINITION"
)

// DirectiveInfo contains context passed to directive handlers during execution
type DirectiveInfo struct {
	Name       string
	Args       map[string]interface{}
	FieldName  string
	ObjectType string
}

// DirectiveHandler is the interface that custom directives must implement
type DirectiveHandler interface {
	// BeforeResolve executes before the field resolver
	// Can modify context or return error to short-circuit
	// info contains: "name" (directive name), "args" (directive args), "fieldName" (field name)
	BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error)

	// AfterResolve executes after the field resolver
	// Can transform the result or return error
	// info contains: "name" (directive name), "args" (directive args), "fieldName" (field name)
	AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error)
}

// DirectiveDefinition holds a registered directive's metadata and handler
type DirectiveDefinition struct {
	Name      string
	Locations []DirectiveLocation
	Handler   DirectiveHandler
}
