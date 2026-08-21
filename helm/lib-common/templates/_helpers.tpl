{{/*
Resolve the app name: use .Values.nameOverride if set, otherwise fall back to
.Release.Name. This avoids hardcoding "lib-common" (the library chart name)
into labels when the template is called from a parent chart.
*/}}
{{- define "lib-common.name" -}}
{{- .Values.nameOverride | default .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Generate selector labels used by Services to find Pods.
*/}}
{{- define "lib-common.selectorLabels" -}}
app.kubernetes.io/name: {{ include "lib-common.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{/*
Generate standard labels for all resources.
*/}}
{{- define "lib-common.labels" -}}
{{ include "lib-common.selectorLabels" . }}
app.kubernetes.io/version: {{ .Values.image.tag | default "0.0.0" | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

{{/*
Generate a fullname for resources.
*/}}
{{- define "lib-common.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "lib-common.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Common resource metadata (name and labels).
Usage: metadata:
         {{- include "lib-common.metadata" . | nindent 2 }}
*/}}
{{- define "lib-common.metadata" -}}
name: {{ include "lib-common.fullname" . }}
labels:
  {{- include "lib-common.labels" . | nindent 2 }}
{{- end -}}

{{/*
Render an HTTP probe against the container's "http" port.
Usage: {{- include "lib-common.httpProbe" (dict "probe" .Values.probes.liveness "defaultInitialDelay" 10) | nindent 12 }}
*/}}
{{- define "lib-common.httpProbe" -}}
httpGet:
  path: {{ .probe.path }}
  port: http
initialDelaySeconds: {{ .probe.initialDelaySeconds | default .defaultInitialDelay }}
periodSeconds: {{ .probe.periodSeconds | default 10 }}
{{- end -}}
