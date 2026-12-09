package registry

import (
	"reflect"
	"testing"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestRequiredRPCRequestFields(t *testing.T) {
	required := &descriptorpb.FieldOptions{}
	proto.SetExtension(required, annotations.E_FieldBehavior, []annotations.FieldBehavior{
		annotations.FieldBehavior_IMMUTABLE,
		annotations.FieldBehavior_REQUIRED,
	})
	resource := &descriptorpb.MessageOptions{}
	proto.SetExtension(resource, annotations.E_Resource, &annotations.ResourceDescriptor{
		Type: "test.example/Resource",
	})
	stringType := descriptorpb.FieldDescriptorProto_TYPE_STRING
	messageType := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
	field := func(name string, options *descriptorpb.FieldOptions) *descriptorpb.FieldDescriptorProto {
		return &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Type: &stringType, Options: options}
	}
	get := func(path string, additional ...string) *descriptorpb.MethodOptions {
		rule := &annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: path}}
		for _, binding := range additional {
			rule.AdditionalBindings = append(rule.AdditionalBindings, &annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: binding}})
		}
		options := &descriptorpb.MethodOptions{}
		proto.SetExtension(options, annotations.E_Http, rule)
		return options
	}
	request := &descriptorpb.DescriptorProto{
		Name: proto.String("Request"),
		OneofDecl: []*descriptorpb.OneofDescriptorProto{
			{Name: proto.String("choice")},
			{Name: proto.String("_optional_present")},
			{Name: proto.String("_present")},
		},
		Field: []*descriptorpb.FieldDescriptorProto{
			field("name", required),
			field("path_name", nil),
			field("primary_only", nil),
			field("alternate_only", nil),
			field("query_only", nil),
			{Name: proto.String("optional"), Type: &stringType, OneofIndex: proto.Int32(1), Proto3Optional: proto.Bool(true)},
			{Name: proto.String("choice"), Type: &stringType, OneofIndex: proto.Int32(0), Options: required},
			{Name: proto.String("present"), Type: &stringType, OneofIndex: proto.Int32(2), Proto3Optional: proto.Bool(true), Options: required},
		},
	}
	file := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("messages.proto"),
		Package: proto.String("test"),
		MessageType: []*descriptorpb.DescriptorProto{
			request,
			{Name: proto.String("AnotherRequest"), Field: []*descriptorpb.FieldDescriptorProto{field("name", required)}},
			{Name: proto.String("ReusedRequest"), Field: []*descriptorpb.FieldDescriptorProto{field("name", nil)}},
			{Name: proto.String("Response"), Field: []*descriptorpb.FieldDescriptorProto{
				field("name", required),
				{Name: proto.String("request"), Type: &messageType, TypeName: proto.String(".test.NestedInput")},
			}},
			{Name: proto.String("Resource"), Options: resource, Field: []*descriptorpb.FieldDescriptorProto{field("name", required)}},
			{Name: proto.String("NestedInput"), Field: []*descriptorpb.FieldDescriptorProto{field("name", required)}},
		},
	}
	service := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("service.proto"),
		Package:    proto.String("test"),
		Dependency: []string{file.GetName()},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("Service"),
			Method: []*descriptorpb.MethodDescriptorProto{
				{Name: proto.String("Create"), InputType: proto.String(".test.Request"), OutputType: proto.String(".test.Response"), Options: get("/v1/{path_name=accounts/*}/{primary_only}?query={query_only}", "/v2/{path_name=accounts/*}/{alternate_only}?query={query_only}")},
				{Name: proto.String("List"), InputType: proto.String(".test.AnotherRequest"), OutputType: proto.String(".test.Response")},
				{Name: proto.String("Get"), InputType: proto.String(".test.ReusedRequest"), OutputType: proto.String(".test.Response"), Options: get("/v1/{name}")},
				{Name: proto.String("Search"), InputType: proto.String(".test.ReusedRequest"), OutputType: proto.String(".test.Response")},
				{Name: proto.String("Echo"), InputType: proto.String(".test.Response"), OutputType: proto.String(".test.Response")},
				{Name: proto.String("Replace"), InputType: proto.String(".test.Resource"), OutputType: proto.String(".test.Response")},
				{Name: proto.String("UseNested"), InputType: proto.String(".test.NestedInput"), OutputType: proto.String(".test.Response"), Options: get("/v1/{name}")},
			},
		}},
	}
	input := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{file.GetName(), service.GetName()},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{file, service},
	}
	for _, strict := range []bool{false, true} {
		name := "default"
		params := map[string]string{}
		if strict {
			name = "strict"
			params[EnforceRequiredFields] = "true"
		}
		t.Run(name, func(t *testing.T) {
			r, err := NewRegistry(params)
			if err != nil {
				t.Fatal(err)
			}
			files, err := r.Analyse(input)
			if err != nil {
				t.Fatal(err)
			}
			for _, method := range files[service.GetName()].Services[0].Methods {
				if method.Name != "Create" {
					continue
				}
				var want []string
				if strict {
					want = []string{"path_name", "primary_only"}
					if method.BindingIndex == 1 {
						want[1] = "alternate_only"
					}
				}
				if !reflect.DeepEqual(method.PathFields, want) {
					t.Errorf("Create binding %d path fields = %v, want %v", method.BindingIndex, method.PathFields, want)
				}
			}
			for _, message := range files[file.GetName()].Messages {
				for _, field := range message.Fields {
					isRequest := message.Name == "Request" || message.Name == "AnotherRequest"
					wantRequired := strict && isRequest && (field.Name == "name" || field.Name == "present" || field.Name == "path_name")
					if field.Required != wantRequired {
						t.Errorf("%s.%s Required = %t, want %t", message.Name, field.Name, field.Required, wantRequired)
					}
					wantOneOf := field.Name == "choice" || field.Name == "optional" || (!strict && field.Name == "present")
					if field.IsOneOfField != wantOneOf {
						t.Errorf("%s.%s IsOneOfField = %t, want %t", message.Name, field.Name, field.IsOneOfField, wantOneOf)
					}
				}
			}
		})
	}
}
