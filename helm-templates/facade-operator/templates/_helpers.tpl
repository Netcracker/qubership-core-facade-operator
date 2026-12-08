{{/*
Quote YAML/JSON scalar values so fromYaml does not coerce true/false/numbers.
Used for CMDB Map.toString affinity and for toJson object affinity.
*/}}
{{- define "cloud-core.affinity.quoteScalars" -}}
{{- regexReplaceAll ":\\s*([^{}\\[\\],\"'\\s][^,}\\]\\n]*)" . ": \"${1}\"" -}}
{{- end -}}

{{/*
Renders pod affinity from .Values.AFFINITY and substitutes SERVICE_NAME.
Handles a structured object and a CMDB Map.toString() string ({key=value, ...}).
*/}}
{{- define "cloud-core.affinity" -}}
{{- with .Values.AFFINITY }}
{{- if not (empty .) }}
{{- $s := toString $.Values.SERVICE_NAME }}
{{- $raw := . }}
{{- if kindIs "string" . }}
  {{- $raw = . | replace "=" ": " }}
{{- else }}
  {{- $raw = . | toJson }}
{{- end }}
affinity:
{{ regexReplaceAll "\\bSERVICE_NAME\\b" $raw $s | include "cloud-core.affinity.quoteScalars" | fromYaml | toYaml | indent 2 }}
{{- end }}
{{- end }}
{{- end -}}
