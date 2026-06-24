package controller

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func renderChart(chartPath, releaseName, namespace string, vals map[string]interface{}) (string, error) {
	chart, err := loader.Load(chartPath)
	if err != nil {
		return "", fmt.Errorf("failed to load chart from %s: %w", chartPath, err)
	}

	install := action.NewInstall(&action.Configuration{})
	install.ClientOnly = true
	install.DryRun = true
	install.ReleaseName = releaseName
	install.Namespace = namespace
	install.DisableHooks = true
	install.IncludeCRDs = false

	rel, err := install.Run(chart, vals)
	if err != nil {
		return "", fmt.Errorf("failed to render chart: %w", err)
	}

	return rel.Manifest, nil
}

// splitManifests splits a multi-document YAML string into individual documents
func splitManifests(manifest string) []string {
	var docs []string
	scanner := bufio.NewScanner(strings.NewReader(manifest))
	var current strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		if line == "---" {
			if doc := strings.TrimSpace(current.String()); doc != "" {
				docs = append(docs, doc)
			}
			current.Reset()
			continue
		}
		current.WriteString(line)
		current.WriteString("\n")
	}
	if doc := strings.TrimSpace(current.String()); doc != "" {
		docs = append(docs, doc)
	}
	return docs
}

// parseManifest converts a single YAML document to an unstructured object
func parseManifest(yamlDoc string) (*unstructured.Unstructured, error) {
	decoder := utilyaml.NewYAMLToJSONDecoder(bytes.NewBufferString(yamlDoc))
	var raw map[string]interface{}
	if err := decoder.Decode(&raw); err != nil {
		if err == io.EOF {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to decode YAML: %w", err)
	}
	if raw == nil {
		return nil, nil
	}
	obj := &unstructured.Unstructured{Object: raw}
	return obj, nil
}

// applyManifest applies a single manifest using server-side apply
func applyManifest(ctx context.Context, c client.Client, obj *unstructured.Unstructured) error {
	if obj.GetKind() == "" {
		return nil
	}
	return c.Patch(ctx, obj, client.Apply, client.FieldOwner("umbrella-operator"), client.ForceOwnership)
}
