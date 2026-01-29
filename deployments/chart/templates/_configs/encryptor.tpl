{{/*
Encryptor Secret Name
Usage: {{ include "mc-idp.encryptorSecretName" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.encryptorSecretName" -}}
{{- if .root.Values.encryptor.existingSecret }}
{{- .root.Values.encryptor.existingSecret }}
{{- else }}
{{- printf "%s-%s-encryptor" (include "mc-idp.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{/*
Encryptor Secret Template
Creates a Secret with encryptor key
Usage: {{ include "mc-idp.encryptorSecret" (dict "root" $ "component" "auth") }}
*/}}
{{- define "mc-idp.encryptorSecret" -}}
{{- $root := .root }}
{{- if not $root.Values.encryptor.existingSecret }}
{{- $encryptorConfig := $root.Values.encryptor | default dict -}}
apiVersion: v1
kind: Secret
metadata:
  name: {{ include "mc-idp.encryptorSecretName" (dict "root" $root "component" .component) }}
  labels:
    {{- include "mc-idp.componentLabels" (dict "root" $root "component" .component) | nindent 4 }}
type: Opaque
stringData:
  key: {{ $encryptorConfig.key | required "encryptor.key is required" | quote }}
{{- end }}
{{- end }}
