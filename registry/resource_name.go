package registry

import (
	"regexp"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

var resourceComponent = regexp.MustCompile(`\{[a-zA-Z_][a-zA-Z_0-9]*\}`)
var resourceLiteralEscapes = strings.NewReplacer(`\`, `\\`, "`", "\\`", "$", `\$`)

func (r *Registry) collectResourceNamePatterns(files []*descriptorpb.FileDescriptorProto) map[string][]string {
	patterns := make(map[string][]string)
	var collectMessages func(string, []string, []*descriptorpb.DescriptorProto)
	collectMessages = func(pkg string, parents []string, messages []*descriptorpb.DescriptorProto) {
		for _, message := range messages {
			resource := proto.GetExtension(message.GetOptions(), annotations.E_Resource).(*annotations.ResourceDescriptor)
			if resource != nil {
				name := strings.TrimPrefix(r.getFullQualifiedName(pkg, parents, message.GetName()), ".")
				patterns[name] = append(patterns[name], resource.GetPattern()...)
				if resource.GetType() != "" && resource.GetType() != name {
					patterns[resource.GetType()] = append(patterns[resource.GetType()], resource.GetPattern()...)
				}
			}
			collectMessages(pkg, append(parents, message.GetName()), message.GetNestedType())
		}
	}
	for _, file := range files {
		collectMessages(file.GetPackage(), nil, file.GetMessageType())
		definitions := proto.GetExtension(file.GetOptions(), annotations.E_ResourceDefinition).([]*annotations.ResourceDescriptor)
		for _, resource := range definitions {
			patterns[resource.GetType()] = append(patterns[resource.GetType()], resource.GetPattern()...)
		}
	}
	return patterns
}

func (r *Registry) resourceNameType(field *descriptorpb.FieldDescriptorProto, resource *annotations.ResourceDescriptor) string {
	nameField := resource.GetNameField()
	if nameField == "" {
		nameField = "name"
	}
	var patterns []string
	if resource != nil && field.GetName() == nameField {
		patterns = resource.GetPattern()
	} else {
		ref := proto.GetExtension(field.GetOptions(), annotations.E_ResourceReference).(*annotations.ResourceReference)
		if ref.GetType() != "" {
			patterns = r.resourceNamePatterns[strings.TrimPrefix(ref.GetType(), ".")]
		} else if child := ref.GetChildType(); child != "" {
			for _, pattern := range r.resourceNamePatterns[strings.TrimPrefix(child, ".")] {
				parent, ok := resourceParentPattern(pattern)
				if !ok {
					return ""
				}
				patterns = append(patterns, parent)
			}
		}
	}

	if len(patterns) == 0 {
		return ""
	}
	types := make([]string, 0, len(patterns))
	seen := make(map[string]bool, len(patterns))
	for _, pattern := range patterns {
		if pattern == "" || strings.ContainsAny(resourceComponent.ReplaceAllString(pattern, ""), "{}*") {
			return ""
		}
		// Inline the type so the package can overlay declarations on any release's export layout.
		template := "`" + resourceComponent.ReplaceAllLiteralString(resourceLiteralEscapes.Replace(pattern), "${string}") + "`"
		if !seen[template] {
			types = append(types, template)
			seen[template] = true
		}
	}
	return strings.Join(types, " | ")
}

func resourceParentPattern(pattern string) (string, bool) {
	segments := strings.Split(pattern, "/")
	parentLength := len(segments) - 1
	if resourceComponent.MatchString(segments[len(segments)-1]) {
		parentLength--
	}
	if parentLength <= 0 {
		return "", false
	}
	return strings.Join(segments[:parentLength], "/"), true
}
