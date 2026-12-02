package registry

import (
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
	field := func(name string, options *descriptorpb.FieldOptions) *descriptorpb.FieldDescriptorProto {
		return &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Type: &stringType, Options: options}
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
			{Name: proto.String("Response"), Field: []*descriptorpb.FieldDescriptorProto{field("name", required)}},
			{Name: proto.String("Resource"), Options: resource, Field: []*descriptorpb.FieldDescriptorProto{field("name", required)}},
		},
	}
	service := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("service.proto"),
		Package:    proto.String("test"),
		Dependency: []string{file.GetName()},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("Service"),
			Method: []*descriptorpb.MethodDescriptorProto{
				{Name: proto.String("Create"), InputType: proto.String(".test.Request"), OutputType: proto.String(".test.Response")},
				{Name: proto.String("Echo"), InputType: proto.String(".test.Response"), OutputType: proto.String(".test.Response")},
				{Name: proto.String("Replace"), InputType: proto.String(".test.Resource"), OutputType: proto.String(".test.Response")},
			},
		}},
	}
	registry, err := NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := registry.Analyse(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{file.GetName(), service.GetName()},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{file, service},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, message := range files[file.GetName()].Messages {
		for _, field := range message.Fields {
			wantRequired := message.Name == "Request" && (field.Name == "name" || field.Name == "present")
			if field.Required != wantRequired {
				t.Errorf("%s.%s Required = %t, want %t", message.Name, field.Name, field.Required, wantRequired)
			}
			if field.IsOneOfField != (field.Name == "choice") {
				t.Errorf("%s.%s incorrectly classified as oneof = %t", message.Name, field.Name, field.IsOneOfField)
			}
		}
	}
}
