{{/*
Expand the name of the chart.
*/}}
{{- define "mcp-gateway.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "mcp-gateway.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "mcp-gateway.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "mcp-gateway.labels" -}}
helm.sh/chart: {{ include "mcp-gateway.chart" . }}
{{ include "mcp-gateway.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- with .Values.commonLabels }}
{{ toYaml . }}
{{- end }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "mcp-gateway.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mcp-gateway.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Controller selector labels - must match OLM-deployed labels for migration compatibility
*/}}
{{- define "mcp-gateway.controllerSelectorLabels" -}}
app: mcp-controller
component: controller
{{- end }}

{{/*
Create the name of the controller service account to use
*/}}
{{- define "mcp-gateway.controllerServiceAccountName" -}}
{{ include "mcp-gateway.fullname" . }}-controller
{{- end }}


{{/*
Docker image name gateway
*/}}
{{- define "mcp-gateway.image" -}}
{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}
{{- end }}


{{/*
Docker image name controller
*/}}
{{- define "mcp-controller.image" -}}
{{ .Values.imageController.repository }}:{{ .Values.imageController.tag | default .Chart.AppVersion }}
{{- end }}

{{/*
Broker-router labels
*/}}
{{- define "mcp-gateway.brokerRouterLabels" -}}
app.kubernetes.io/name: mcp-gateway
app.kubernetes.io/managed-by: mcp-gateway-controller
{{- end }}

{{/*
Broker-router selector labels
*/}}
{{- define "mcp-gateway.brokerRouterSelectorLabels" -}}
app.kubernetes.io/name: mcp-gateway
app.kubernetes.io/managed-by: mcp-gateway-controller
{{- end }}

{{/*
EnvoyFilter name
*/}}
{{- define "mcp-gateway.envoyFilterName" -}}
mcp-ext-proc-{{ .Release.Namespace }}-gateway
{{- end }}

{{/*
Private host for broker-router hairpin
*/}}
{{- define "mcp-gateway.privateHost" -}}
{{- if .Values.privateHost -}}
{{- .Values.privateHost }}
{{- else -}}
{{- printf "%s-%s.%s.svc.cluster.local:%v" .Values.targetRef.name .Values.gateway.gatewayClassName .Values.targetRef.namespace (.Values.gateway.port | int) }}
{{- end -}}
{{- end }}
