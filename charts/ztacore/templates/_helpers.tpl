{{/*
Expand the name of the chart.
*/}}
{{- define "ztacore.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "ztacore.fullname" -}}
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
{{- define "ztacore.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "ztacore.labels" -}}
helm.sh/chart: {{ include "ztacore.chart" . }}
{{ include "ztacore.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "ztacore.selectorLabels" -}}
app.kubernetes.io/name: {{ include "ztacore.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "ztacore.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "ztacore.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Image pull secrets
*/}}
{{- define "ztacore.imagePullSecrets" -}}
{{- if .Values.global.imagePullSecrets }}
{{- range .Values.global.imagePullSecrets }}
- name: {{ . }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Default resources
*/}}
{{- define "ztacore.defaultResources" -}}
{{- if .Values.global.defaultResources }}
{{- toYaml .Values.global.defaultResources | nindent 12 }}
{{- end }}
{{- end }}

{{/*
Security context for DoD compliance
*/}}
{{- define "ztacore.securityContext" -}}
runAsNonRoot: true
runAsUser: 65534
runAsGroup: 65534
fsGroup: 65534
readOnlyRootFilesystem: true
allowPrivilegeEscalation: false
capabilities:
  drop:
    - ALL
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{/*
Pod security context
*/}}
{{- define "ztacore.podSecurityContext" -}}
runAsNonRoot: true
runAsUser: 65534
runAsGroup: 65534
fsGroup: 65534
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{/*
Classification labels
*/}}
{{- define "ztacore.classificationLabels" -}}
classification: {{ .Values.global.classification | quote }}
trust-domain: {{ .Values.global.trustDomain | quote }}
{{- end }}

{{/*
Iron Bank image registry
*/}}
{{- define "ztacore.imageRegistry" -}}
{{- if .Values.global.ironBank }}
{{ .Values.global.imageRegistry }}
{{- else }}
{{ .Values.global.imageRegistry | default "ghcr.io" }}
{{- end }}
{{- end }}

{{/*
Full image reference with registry
*/}}
{{- define "ztacore.image" -}}
{{- $registry := include "ztacore.imageRegistry" . }}
{{- $image := . }}
{{- $tag := .Values.image.tag | default "latest" }}
{{- printf "%s/%s/%s:%s" $registry .Values.global.projectName $image $tag }}
{{- end }}

{{/*
Merge maps
*/}}
{{- define "ztacore.merge" -}}
{{- $src := dict }}
{{- range $key, $val := .src }}
{{- $_ := set $src $key $val }}
{{- end }}
{{- range $key, $val := .dest }}
{{- $_ := set $src $key $val }}
{{- end }}
{{- toYaml $src }}
{{- end }}

{{/*
Check if running in Iron Bank mode
*/}}
{{- define "ztacore.isIronBank" -}}
{{ .Values.global.ironBank }}
{{- end }}

{{/*
Get trust domain for SPIFFE IDs
*/}}
{{- define "ztacore.trustDomain" -}}
{{ .Values.global.trustDomain }}
{{- end }}

{{/*
Generate SPIFFE ID for a workload
*/}}
{{- define "ztacore.spiffeId" -}}
{{- printf "spiffe://%s/ns/%s/sa/%s" .Values.global.trustDomain .Release.Namespace .Values.serviceAccount.name }}
{{- end }}

{{/*
Network policy labels
*/}}
{{- define "ztacore.networkPolicyLabels" -}}
{{- include "ztacore.selectorLabels" . }}
{{- include "ztacore.classificationLabels" . }}
{{- end }}