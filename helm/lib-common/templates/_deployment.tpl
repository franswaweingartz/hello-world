{{/*
Common deployment template.
Usage: {{ include "lib-common.deployment" . }}
*/}}
{{- define "lib-common.deployment" -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  {{- include "lib-common.metadata" . | nindent 2 }}
spec:
  replicas: {{ .Values.replicaCount | default 1 }}
  selector:
    matchLabels:
      {{- include "lib-common.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "lib-common.selectorLabels" . | nindent 8 }}
    spec:
      containers:
        - name: {{ include "lib-common.name" . }}
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          imagePullPolicy: {{ .Values.image.pullPolicy | default "IfNotPresent" }}
          ports:
            - name: http
              containerPort: {{ .Values.service.targetPort | default 8080 }}
              protocol: TCP
          {{- with .Values.probes }}
          {{- with .liveness }}
          livenessProbe:
            {{- include "lib-common.httpProbe" (dict "probe" . "defaultInitialDelay" 10) | nindent 12 }}
          {{- end }}
          {{- with .readiness }}
          readinessProbe:
            {{- include "lib-common.httpProbe" (dict "probe" . "defaultInitialDelay" 5) | nindent 12 }}
          {{- end }}
          {{- end }}
          resources:
            {{- toYaml .Values.resources | nindent 12 }}
{{- end -}}
