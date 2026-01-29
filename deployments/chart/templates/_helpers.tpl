{{/*
Expand the name of the chart.
*/}}
{{- define "mc-idp.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "mc-idp.fullname" -}}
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
{{- define "mc-idp.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "mc-idp.labels" -}}
helm.sh/chart: {{ include "mc-idp.chart" . }}
{{ include "mc-idp.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "mc-idp.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mc-idp.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Component labels (add component name to labels)
Usage: {{ include "mc-idp.componentLabels" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.componentLabels" -}}
{{ include "mc-idp.labels" .root }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{/*
Component selector labels
Usage: {{ include "mc-idp.componentSelectorLabels" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.componentSelectorLabels" -}}
{{ include "mc-idp.selectorLabels" .root }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "mc-idp.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "mc-idp.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Image helpers
Usage: {{ include "mc-idp.image" (dict "image" .Values.auth.image "chart" .Chart) }}
*/}}
{{- define "mc-idp.image" -}}
{{- $tag := .image.tag | default .chart.AppVersion }}
{{- printf "%s:%s" .image.repository $tag }}
{{- end }}

{{/*
Encryptor Key Secret Name
Usage: {{ include "mc-idp.encryptorKeySecretName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.encryptorKeySecretName" -}}
{{- printf "%s-%s-encryptor" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}
