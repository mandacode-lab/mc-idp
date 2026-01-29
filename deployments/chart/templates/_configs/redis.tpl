{{/*
Redis ConfigMap Name
Usage: {{ include "mc-idp.redisConfigMapName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.redisConfigMapName" -}}
{{- printf "%s-%s-redis" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Redis Secret Name
Returns existingSecret if provided, otherwise generates a secret name
Usage: {{ include "mc-idp.redisSecretName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.redisSecretName" -}}
{{- if .root.Values.redis.existingSecret }}
{{- .root.Values.redis.existingSecret }}
{{- else }}
{{- printf "%s-%s-redis" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{/*
Redis Config Template
Creates a ConfigMap with Redis configuration and optionally a Secret for password
Usage: {{ include "mc-idp.redisConfig" (dict "root" $ "component" "auth" "prefix" "REDIS_") }}
*/}}
{{- define "mc-idp.redisConfig" -}}
{{- $component := .component -}}
{{- $prefix := .prefix | default "REDIS_" -}}
{{- $root := .root }}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "mc-idp.redisConfigMapName" (dict "root" $root "component" $component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" $component) | nindent 4 }}
data:
  {{ $prefix }}HOST: {{ $root.Values.redis.host | quote }}
  {{ $prefix }}PORT: {{ $root.Values.redis.port | quote }}
  {{ $prefix }}DB: {{ $root.Values.redis.db | quote }}
{{- if not $root.Values.redis.existingSecret }}
---
apiVersion: v1
kind: Secret
metadata:
  name: {{ include "mc-idp.redisSecretName" (dict "root" $root "component" $component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" $component) | nindent 4 }}
type: Opaque
stringData:
  password: {{ $root.Values.redis.password | default "" | quote }}
{{- end }}
{{- end }}
