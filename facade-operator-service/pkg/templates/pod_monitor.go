package templates

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	v1 "github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/api/monitoring/v1"
	"github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/pkg/utils"
	"github.com/netcracker/qubership-core-lib-go/v3/logging"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

var logger = logging.GetLogger("PodMonitor")
var metricRelabeling []v1.MetricRelabelingConfig

type FacadePodMonitor struct {
	Name            string
	NameSpace       string
	NameLabel       string
	PartOfLabel     string
	NameSelector    string
	TLSEnable       bool
	MasterCR        string
	MasterCRVersion string
	MasterCRKind    string
	MasterCRUID     types.UID
}

func (f FacadePodMonitor) GetPodMonitor() *v1.PodMonitor {
	labels := map[string]string{
		"k8s-app":                                 f.NameLabel,
		"app.kubernetes.io/name":                  f.NameLabel,
		"app.kubernetes.io/component":             "monitoring",
		"app.kubernetes.io/managed-by":            "operator",
		"app.kubernetes.io/managed-by-operator":   "facade-operator",
		"app.kubernetes.io/processed-by-operator": "victoriametrics-operator",
	}
	if f.PartOfLabel != "" {
		labels["app.kubernetes.io/part-of"] = f.PartOfLabel
	} else {
		labels["app.kubernetes.io/part-of"] = utils.Unknown
	}
	controller := false
	return &v1.PodMonitor{
		ObjectMeta: metav1.ObjectMeta{
			Name:      f.Name,
			Namespace: f.NameSpace,
			Labels:    labels,
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: f.MasterCRVersion,
					Kind:       f.MasterCRKind,
					Name:       f.MasterCR,
					UID:        f.MasterCRUID,
					Controller: &controller,
				},
			},
		},
		Spec: v1.PodMonitorSpec{
			PodMetricsEndpoints: f.getPodMetricsEndpoint(),
			JobLabel:            "k8s-app",
			NamespaceSelector: &v1.NamespaceSelector{
				MatchNames: []string{f.NameSpace},
			},
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"name": f.NameSelector,
				},
			},
		},
	}
}

func ValidateMetricRelabeling() error {
	config, err := getMetricRelabeling()
	if err != nil {
<<<<<<< HEAD
			return err
=======
		return err
>>>>>>> 420429c (feat: added metric relabeling for pod monitors (#354))
	}
	metricRelabeling = config
	return nil
}

func (f FacadePodMonitor) getPodMetricsEndpoint() []v1.PodMetricsEndpoint {
	podMetricEndpoint := v1.PodMetricsEndpoint{
		Interval:          "30s",
		Port:              "admin",
		Scheme:            "http",
		Path:              "/stats/prometheus",
		MetricRelabelings: metricRelabeling,
	}

	return []v1.PodMetricsEndpoint{podMetricEndpoint}
}

func getMetricRelabeling() ([]v1.MetricRelabelingConfig, error) {
	if utils.MetricRelabeling == "" {
		return nil, nil
	}

	jsonBytes, err := base64.StdEncoding.DecodeString(utils.MetricRelabeling)
	if err != nil {
		logger.Errorf("Error during decoding env variable METRIC_RELABELING: %v", err)
		return nil, fmt.Errorf("Error during decoding env variable METRIC_RELABELING: %v", err)
	}

	var metricRelabeling []v1.MetricRelabelingConfig
	err = json.Unmarshal(jsonBytes, &metricRelabeling)
	if err != nil {
		logger.Errorf("Error during unmarshaling env variable METRIC_RELABELING: %v", err)
		return nil, fmt.Errorf("Error during unmarshaling env variable METRIC_RELABELING: %v", err)
	}

	err = checkMandatoryParameters(metricRelabeling)
	if err != nil {
		logger.Errorf("Error during checking mandatory parameters for METRIC_RELABELING: %v", err)
		return nil, fmt.Errorf("Error during checking mandatory parameters for METRIC_RELABELING: %v", err)
	}

	return metricRelabeling, nil
}

func checkMandatoryParameters(metricRelabeling []v1.MetricRelabelingConfig) error {
	for _, v := range metricRelabeling {
		if v.Action == "" {
			return fmt.Errorf("parameter METRIC_RELABELING doesn't contain mandatory field 'action'")
		}
		if v.Regex == "" {
			return fmt.Errorf("parameter METRIC_RELABELING doesn't contain mandatory field 'regex'")
		}
	}
	return nil
}
