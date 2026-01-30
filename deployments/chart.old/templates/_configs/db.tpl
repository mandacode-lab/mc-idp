{{/*
Database ConfigMap Name
Usage: {{ include "mc-idp.dbConfigMapName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.dbConfigMapName" -}}
{{- printf "%s-%s-db" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Database Secret Name
Returns existingSecret if provided, otherwise generates a secret name
Usage: {{ include "mc-idp.dbSecretName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.dbSecretName" -}}
{{- if .root.Values.database.existingSecret }}
{{- .root.Values.database.existingSecret }}
{{- else }}
{{- printf "%s-%s-db" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{/*
Database Config Template
Creates a ConfigMap with database configuration and optionally a Secret for credentials
Usage: {{ include "mc-idp.dbConfig" (dict "root" $ "component" "auth" "prefix" "DB_") }}
*/}}
{{- define "mc-idp.dbConfig" -}}
{{- $component := .component -}}
{{- $prefix := .prefix | default "DB_" -}}
{{- $root := .root }}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "mc-idp.dbConfigMapName" (dict "root" $root "component" $component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" $component) | nindent 4 }}
data:
  {{ $prefix }}HOST: {{ $root.Values.database.host | quote }}
  {{ $prefix }}PORT: {{ $root.Values.database.port | quote }}
  {{ $prefix }}DATABASE: {{ $root.Values.database.database | quote }}
  {{ $prefix }}SSL_MODE: {{ $root.Values.database.sslMode | default "disable" | quote }}
{{- if not $root.Values.database.existingSecret }}
---
apiVersion: v1
kind: Secret
metadata:
  name: {{ include "mc-idp.dbSecretName" (dict "root" $root "component" $component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" $component) | nindent 4 }}
type: Opaque
stringData:
  username: {{ $root.Values.database.username | required "database.username is required when database.existingSecret is not set" | quote }}
  password: {{ $root.Values.database.password | required "database.password is required when database.existingSecret is not set" | quote }}
{{- end }}
{{- end }}
