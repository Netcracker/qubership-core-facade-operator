{{/*
Renders pod affinity from .Values.AFFINITY and substitutes SERVICE_NAME.
Handles a structured object and a CMDB Map.toString() string ({key=value, ...}).
*/}}
{{- define "cloud-core.affinity" -}}
{{- with .Values.AFFINITY }}
{{- if not (empty .) }}
{{- $s := toString $.Values.SERVICE_NAME }}
{{- $raw := ternary . (toJson .) (kindIs "string" .) }}
affinity:
{{ regexReplaceAll "\\bSERVICE_NAME\\b" $raw $s | replace "=" ": " | fromYaml | toYaml | indent 2 }}
{{- end }}
{{- end }}
{{- end -}}
