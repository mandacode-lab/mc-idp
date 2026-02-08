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
Secret Helpers - Database
*/}}
{{- define "mc-idp.dbSecretName" -}}
{{- if .Values.secrets.db.existingSecret }}
{{- .Values.secrets.db.existingSecret }}
{{- else }}
{{- printf "%s-db" (include "mc-idp.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "mc-idp.dbSecretKey" -}}
{{- .Values.secrets.db.secretKey | default "password" }}
{{- end }}

{{/*
Secret Helpers - Encryptor
*/}}
{{- define "mc-idp.encryptorSecretName" -}}
{{- if .Values.secrets.encryptor.existingSecret }}
{{- .Values.secrets.encryptor.existingSecret }}
{{- else }}
{{- printf "%s-encryptor" (include "mc-idp.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "mc-idp.encryptorSecretKey" -}}
{{- .Values.secrets.encryptor.secretKey | default "key" }}
{{- end }}

{{/*
Secret Helpers - JWK Cache Redis
*/}}
{{- define "mc-idp.jwkCacheRedisSecretName" -}}
{{- if .Values.secrets.jwkCache.store.redis.existingSecret }}
{{- .Values.secrets.jwkCache.store.redis.existingSecret }}
{{- else }}
{{- printf "%s-jwk-cache-redis" (include "mc-idp.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "mc-idp.jwkCacheRedisSecretKey" -}}
{{- .Values.secrets.jwkCache.store.redis.secretKey | default "password" }}
{{- end }}

{{- define "mc-idp.jwkCacheRedisSentinelSecretKey" -}}
{{- .Values.secrets.jwkCache.store.redis.sentinelSecretKey | default "sentinel_password" }}
{{- end }}

{{/*
Secret Helpers - Auth Session Redis
*/}}
{{- define "mc-idp.authSessionRedisSecretName" -}}
{{- if .Values.secrets.authSession.store.redis.existingSecret }}
{{- .Values.secrets.authSession.store.redis.existingSecret }}
{{- else }}
{{- printf "%s-auth-session-redis" (include "mc-idp.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "mc-idp.authSessionRedisSecretKey" -}}
{{- .Values.secrets.authSession.store.redis.secretKey | default "password" }}
{{- end }}

{{- define "mc-idp.authSessionRedisSentinelSecretKey" -}}
{{- .Values.secrets.authSession.store.redis.sentinelSecretKey | default "sentinel_password" }}
{{- end }}

{{/*
Secret Helpers - User Session Redis
*/}}
{{- define "mc-idp.userSessionRedisSecretName" -}}
{{- if .Values.secrets.userSession.store.redis.existingSecret }}
{{- .Values.secrets.userSession.store.redis.existingSecret }}
{{- else }}
{{- printf "%s-user-session-redis" (include "mc-idp.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "mc-idp.userSessionRedisSecretKey" -}}
{{- .Values.secrets.userSession.store.redis.secretKey | default "password" }}
{{- end }}

{{- define "mc-idp.userSessionRedisSentinelSecretKey" -}}
{{- .Values.secrets.userSession.store.redis.sentinelSecretKey | default "sentinel_password" }}
{{- end }}
