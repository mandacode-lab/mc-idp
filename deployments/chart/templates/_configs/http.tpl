{{/*
HTTP ConfigMap Name
Usage: {{ include "mc-idp.httpConfigMapName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.httpConfigMapName" -}}
{{- printf "%s-%s-http" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
HTTP ConfigMap Template
Creates a ConfigMap with HTTP configuration using prefix
Usage: {{ include "mc-idp.httpConfig" (dict "root" $ "component" "auth" "prefix" "HTTP_") }}
*/}}
{{- define "mc-idp.httpConfig" -}}
{{- $component := .component -}}
{{- $prefix := .prefix | default "HTTP_" -}}
{{- $root := .root -}}
{{- $config := index $root.Values $component -}}
{{- $http := $config.http | default dict -}}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "mc-idp.httpConfigMapName" (dict "root" $root "component" $component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" $component) | nindent 4 }}
data:
  {{ $prefix }}HOST: {{ $http.host | default "0.0.0.0" | quote }}
  {{ $prefix }}PORT: {{ $http.port | default 8080 | quote }}
  {{ $prefix }}READ_TIMEOUT: {{ $http.readTimeout | default "10s" | quote }}
  {{ $prefix }}WRITE_TIMEOUT: {{ $http.writeTimeout | default "10s" | quote }}
  {{ $prefix }}IDLE_TIMEOUT: {{ $http.idleTimeout | default "60s" | quote }}
  {{ $prefix }}SHUTDOWN_TIMEOUT: {{ $http.shutdownTimeout | default "5s" | quote }}
{{- end }}
