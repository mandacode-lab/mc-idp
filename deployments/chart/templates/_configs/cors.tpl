{{/*
CORS ConfigMap Name
Usage: {{ include "mc-idp.corsConfigMapName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.corsConfigMapName" -}}
{{- printf "%s-%s-cors" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
CORS ConfigMap Template
Creates a ConfigMap with CORS configuration using prefix
Usage: {{ include "mc-idp.corsConfig" (dict "root" $ "component" "auth" "prefix" "CORS_") }}
*/}}
{{- define "mc-idp.corsConfig" -}}
{{- $component := .component -}}
{{- $prefix := .prefix | default "CORS_" -}}
{{- $root := .root -}}
{{- $cors := $root.Values.cors | default dict -}}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "mc-idp.corsConfigMapName" (dict "root" $root "component" $component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" $component) | nindent 4 }}
data:
  {{ $prefix }}ENABLED: {{ $cors.enabled | default false | quote }}
  {{- if $cors.allowedOrigins }}
  {{ $prefix }}ALLOWED_ORIGINS: {{ $cors.allowedOrigins | join "," | quote }}
  {{- else }}
  {{ $prefix }}ALLOWED_ORIGINS: "*"
  {{- end }}
  {{- if $cors.allowedMethods }}
  {{ $prefix }}ALLOWED_METHODS: {{ $cors.allowedMethods | join "," | quote }}
  {{- else }}
  {{ $prefix }}ALLOWED_METHODS: "GET,POST,PUT,PATCH,DELETE,OPTIONS"
  {{- end }}
  {{- if $cors.allowedHeaders }}
  {{ $prefix }}ALLOWED_HEADERS: {{ $cors.allowedHeaders | join "," | quote }}
  {{- else }}
  {{ $prefix }}ALLOWED_HEADERS: "Origin,Content-Length,Content-Type,Authorization,Accept,X-Requested-With"
  {{- end }}
  {{- if $cors.exposeHeaders }}
  {{ $prefix }}EXPOSE_HEADERS: {{ $cors.exposeHeaders | join "," | quote }}
  {{- else }}
  {{ $prefix }}EXPOSE_HEADERS: ""
  {{- end }}
  {{ $prefix }}ALLOW_CREDENTIALS: {{ $cors.allowCredentials | default false | quote }}
  {{ $prefix }}MAX_AGE: {{ $cors.maxAge | default 43200 | quote }}
{{- end }}
