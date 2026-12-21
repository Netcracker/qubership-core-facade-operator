{{- define "to_millicores" -}}
  {{- $value := toString . -}}
  {{- if hasSuffix "m" $value -}}
    {{ trimSuffix "m" $value }}
  {{- else -}}
    {{ mulf $value 1000 }}
  {{- end -}}
{{- end -}}
{{/*
Normalize affinity objects and strings to JSON.
*/}}
{{- define "facade-operator.affinityJSON" -}}
{{- $affinity := . -}}
{{- if and (kindIs "string" .) (regexMatch `^\s*\{\s*[^{}\[\],:=]+\s*=` (toString .)) -}}
  {{- include "facade-operator.mapToStringAffinityJSON" (trim .) -}}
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
Quote keys and scalar values in Map.toString() output before parsing to preserve strings such as 001.
Affinity weights are converted to integers at their Kubernetes field paths.
*/}}
{{- define "facade-operator.mapToStringAffinityJSON" -}}
{{- $tokens := regexFindAll `"(?:\\.|[^"\\])*"|'(?:''|[^'])*'|[{}\[\],=]|\s+|[^{}\[\],="'\s]+` . -1 -}}
{{- if ne (join "" $tokens) . -}}
  {{- fail "Invalid Map.toString() syntax in AFFINITY" -}}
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
  {{- fail (printf "Invalid Map.toString() value in AFFINITY: %s" $affinity.Error) -}}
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
