package registry

import (
	"testing"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestResourceNameFields(t *testing.T) {
	resource := &descriptorpb.MessageOptions{}
	proto.SetExtension(resource, annotations.E_Resource, &annotations.ResourceDescriptor{
		Type:      "example.com/Agent",
		Pattern:   []string{"customers/{customer}/agents/{agent}", "profiles/{profile}/agents/{agent}"},
		NameField: "resource_name",
	})
	patternOnly := &descriptorpb.MessageOptions{}
	proto.SetExtension(patternOnly, annotations.E_Resource, &annotations.ResourceDescriptor{
		Pattern: []string{"customers/{customer}"},
	})
	field := func(name, resourceType, childType string) *descriptorpb.FieldDescriptorProto {
		options := &descriptorpb.FieldOptions{}
		if resourceType != "" || childType != "" {
			proto.SetExtension(options, annotations.E_ResourceReference, &annotations.ResourceReference{Type: resourceType, ChildType: childType})
		}
		return &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Type: descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(), Options: options}
	}
	files := []*descriptorpb.FileDescriptorProto{
		{
			Name: proto.String("requests.proto"), Package: proto.String("api"),
			MessageType: []*descriptorpb.DescriptorProto{{
				Name: proto.String("Request"),
				Field: []*descriptorpb.FieldDescriptorProto{
					field("agent", "example.com/Agent", ""),
					field("agent_by_message", "api.Agent", ""),
					field("parent", "", "api.Agent"),
					field("customer", "api.Customer", ""),
					field("opaque", "*", ""),
					field("unresolved", "api.Missing", ""),
					field("agent_id", "", ""),
				},
			}},
		},
		{
			Name: proto.String("resources.proto"), Package: proto.String("api"),
			MessageType: []*descriptorpb.DescriptorProto{
				{Name: proto.String("Agent"), Options: resource, Field: []*descriptorpb.FieldDescriptorProto{field("resource_name", "", ""), field("name", "", "")}},
				{Name: proto.String("Customer"), Options: patternOnly, Field: []*descriptorpb.FieldDescriptorProto{field("name", "", "")}},
			},
		},
	}
	const agentName = "`customers/${string}/agents/${string}` | `profiles/${string}/agents/${string}`"
	expected := map[string]string{
		"Request.agent": agentName, "Request.agent_by_message": agentName,
		"Request.parent": "`customers/${string}` | `profiles/${string}`", "Agent.resource_name": agentName,
		"Request.customer": "`customers/${string}`", "Customer.name": "`customers/${string}`",
	}
	for _, option := range []string{"false", "true"} {
		t.Run(option, func(t *testing.T) {
			r, err := NewRegistry(map[string]string{TypeResourceNames: option})
			if err != nil {
				t.Fatal(err)
			}
			generated, err := r.Analyse(&pluginpb.CodeGeneratorRequest{ProtoFile: files})
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range generated {
				for _, message := range file.Messages {
					for _, field := range message.Fields {
						key := message.Name + "." + field.Name
						want := ""
						if option == "true" {
							want = expected[key]
						}
						if field.ResourceNameType != want {
							t.Errorf("%s got %q, want %q", key, field.ResourceNameType, want)
						}
					}
				}
			}
		})
	}
}
