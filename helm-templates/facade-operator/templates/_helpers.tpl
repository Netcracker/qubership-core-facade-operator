{{/*
Normalize structured affinity and the CMDB Map.toString() format to JSON.
*/}}
{{- define "facade-operator.affinityJSON" -}}
{{- $affinity := . -}}
{{- if and (kindIs "string" .) (regexMatch `^\s*\{\s*[^{}\[\],:=]+\s*=` (toString .)) -}}
  {{- include "facade-operator.cmdbAffinityJSON" (trim .) -}}
{{- else -}}
  {{- if kindIs "string" . -}}
    {{- $affinity = fromYaml . -}}
    {{- if hasKey $affinity "Error" -}}
      {{- fail (printf "Invalid AFFINITY: %s" $affinity.Error) -}}
    {{- end -}}
  {{- end -}}
  {{- with $affinity -}}
    {{- mustToJson . -}}
  {{- end -}}
{{- end -}}
{{- end -}}

{{/*
Quote CMDB keys and scalar values before parsing to preserve strings such as 001.
Affinity weights are converted to integers at their Kubernetes field paths.
*/}}
{{- define "facade-operator.cmdbAffinityJSON" -}}
{{- $tokens := regexFindAll `"(?:\\.|[^"\\])*"|'(?:''|[^'])*'|[{}\[\],=]|\s+|[^{}\[\],="'\s]+` . -1 -}}
{{- if ne (join "" $tokens) . -}}
  {{- fail "Invalid CMDB AFFINITY syntax" -}}
{{- end -}}
{{- $yaml := list -}}
{{- $previous := "" -}}
{{- range $token := $tokens -}}
  {{- if trim $token -}}
    {{- if and (eq $previous "=") (or (eq $token ",") (eq $token "}")) -}}
      {{- $yaml = append $yaml (mustToJson "") -}}
    {{- end -}}
    {{- if eq $token "=" -}}
      {{- $yaml = append $yaml ":" -}}
    {{- else if regexMatch `^[{}\[\],]$` $token -}}
      {{- $yaml = append $yaml $token -}}
    {{- else if or (hasPrefix "\"" $token) (hasPrefix "'" $token) -}}
      {{- $yaml = append $yaml $token -}}
    {{- else -}}
      {{- $yaml = append $yaml (mustToJson $token) -}}
    {{- end -}}
    {{- $previous = $token -}}
  {{- end -}}
{{- end -}}
{{- $affinity := fromYaml (join " " $yaml) -}}
{{- if hasKey $affinity "Error" -}}
  {{- fail (printf "Invalid CMDB AFFINITY: %s" $affinity.Error) -}}
{{- end -}}
{{- range $kind := list "nodeAffinity" "podAffinity" "podAntiAffinity" -}}
  {{- $rules := get $affinity $kind | default dict -}}
  {{- range $term := get $rules "preferredDuringSchedulingIgnoredDuringExecution" | default list -}}
    {{- $weight := get $term "weight" | toString -}}
    {{- if not (regexMatch "^([1-9][0-9]?|100)$" $weight) -}}
      {{- fail (printf "AFFINITY.%s preferred term weight must be an integer from 1 to 100" $kind) -}}
    {{- end -}}
    {{- $_ := set $term "weight" (atoi $weight) -}}
  {{- end -}}
{{- end -}}
{{- mustToJson $affinity -}}
{{- end -}}
