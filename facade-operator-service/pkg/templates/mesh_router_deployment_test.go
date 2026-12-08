package templates

import (
	"os"
	"testing"

	"github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/api/facade"
	"github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/pkg/utils"
	"github.com/netcracker/qubership-core-lib-go/v3/configloader"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestReadOnlyContainerEnabled(t *testing.T) {
	os.Setenv("LOG_LEVEL", "info")
	configloader.Init(configloader.EnvPropertySource())
	facadeDeployment := &RouterDeployment{
		ReadOnlyContainerEnabled: true,
	}

	deployment := facadeDeployment.GetDeployment()
	securityContext := deployment.Spec.Template.Spec.Containers[0].SecurityContext.ReadOnlyRootFilesystem
	assert.True(t, *securityContext)

	mounts := deployment.Spec.Template.Spec.Containers[0].VolumeMounts
	assert.NotNil(t, mounts)
	assert.Equal(t, "config", mounts[0].Name)
	assert.Equal(t, "/envoy/config", mounts[0].MountPath)

	volumes := deployment.Spec.Template.Spec.Volumes
	assert.NotNil(t, volumes)
	assert.Equal(t, "config", volumes[0].Name)
	assert.NotNil(t, volumes[0].VolumeSource.EmptyDir)
}

func TestDeploymentPorts_hostedByLabel(t *testing.T) {
	os.Setenv("LOG_LEVEL", "info")
	configloader.Init(configloader.EnvPropertySource())
	facadeDeployment := &RouterDeployment{
		HostedBy: "value",
	}

	kubDeployment := facadeDeployment.GetDeployment()
	labelValue := kubDeployment.Labels[utils.HostedByLabel]
	assert.Equal(t, "", labelValue)

	facadeDeployment = &RouterDeployment{
		MasterCR: "masterCr",
		HostedBy: "value",
	}

	kubDeployment = facadeDeployment.GetDeployment()
	labelValue = kubDeployment.Labels[utils.HostedByLabel]
	assert.Equal(t, "value", labelValue)
}

func TestDeploymentPorts_shouldReturnDefaultPort_whenGatewayPortsNotFilled(t *testing.T) {
	os.Setenv("LOG_LEVEL", "warn")
	configloader.Init(configloader.EnvPropertySource())
	facadeDeployment := &RouterDeployment{
		GatewayPorts: nil,
	}

	kubDeployment := facadeDeployment.GetDeployment()
	actualPorts := kubDeployment.Spec.Template.Spec.Containers[0].Ports
	assert.Equal(t, 2, len(actualPorts))
	assert.Equal(t, int32(9901), actualPorts[0].ContainerPort)
	assert.Equal(t, int32(8080), actualPorts[1].ContainerPort)
}

func TestDeploymentPorts_shouldReturnCorrectPorts_whenGatewayPortsFilled(t *testing.T) {
	gatewayPorts := []facade.GatewayPorts{
		{
			Name:     "web1",
			Port:     int32(1234),
			Protocol: "TCP",
		},
		{
			Name: "web1",
			Port: int32(4321),
		},
	}

	facadeDeployment := &RouterDeployment{
		GatewayPorts: gatewayPorts,
	}

	kubDeployment := facadeDeployment.GetDeployment()
	actualPorts := kubDeployment.Spec.Template.Spec.Containers[0].Ports
	assert.Equal(t, 3, len(actualPorts))

	assert.Equal(t, int32(9901), actualPorts[0].ContainerPort)
	assert.Equal(t, gatewayPorts[0].Port, actualPorts[1].ContainerPort)
	assert.Equal(t, gatewayPorts[1].Port, actualPorts[2].ContainerPort)
}

func TestDeploymentPorts_shouldNotDuplicateAdminPort(t *testing.T) {
	gatewayPorts := []facade.GatewayPorts{
		{
			Name:     "web1",
			Port:     int32(9901),
			Protocol: "TCP",
		},
		{
			Name: "web1",
			Port: int32(4321),
		},
	}

	facadeDeployment := &RouterDeployment{
		GatewayPorts: gatewayPorts,
	}

	kubDeployment := facadeDeployment.GetDeployment()
	actualPorts := kubDeployment.Spec.Template.Spec.Containers[0].Ports
	assert.Equal(t, 2, len(actualPorts))

	assert.Equal(t, int32(9901), actualPorts[0].ContainerPort)
	assert.Equal(t, gatewayPorts[1].Port, actualPorts[1].ContainerPort)
}

func TestDeploymentDefaultLabels(t *testing.T) {
	fsLabelName := "name"
	facadeDeployment := &RouterDeployment{
		GatewayName: fsLabelName,
	}

	kubDeployment := facadeDeployment.GetDeployment()
	actualLabels := kubDeployment.ObjectMeta.Labels
	assert.Equal(t, actualLabels["name"], fsLabelName)
	assert.Equal(t, actualLabels["app.kubernetes.io/name"], fsLabelName)
}

func TestDeploymentCustomLabels(t *testing.T) {
	fsLabelName := "name"
	fsLabelKubIOName := "test-name"
	fsLabelPartOf := "test-cloud-core"
	facadeDeployment := &RouterDeployment{
		GatewayName: fsLabelName,
		CrLabels: map[string]string{
			"app.kubernetes.io/name":    fsLabelKubIOName,
			"app.kubernetes.io/part-of": fsLabelPartOf,
		},
		MasterCR: "masterCR",
	}

	kubDeployment := facadeDeployment.GetDeployment()
	actualLabels := kubDeployment.ObjectMeta.Labels
	assert.Equal(t, actualLabels["name"], fsLabelName)
	assert.Equal(t, actualLabels["app.kubernetes.io/name"], fsLabelKubIOName)
	assert.Equal(t, actualLabels["app.kubernetes.io/part-of"], fsLabelPartOf)
}

func TestDeploymentAffinityAndTopologyExtras(t *testing.T) {
	os.Setenv("LOG_LEVEL", "info")
	configloader.Init(configloader.EnvPropertySource())

	minDomains := int32(2)
	maxSkew := int32(1)
	whenDoNotSchedule := string(corev1.DoNotSchedule)
	whenScheduleAnyway := string(corev1.ScheduleAnyway)
	affinity := &corev1.Affinity{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{{
				LabelSelector: &metav1.LabelSelector{
					MatchLabels: map[string]string{"name": "internal-gateway-service"},
				},
				TopologyKey: "topology.kubernetes.io/zone",
			}},
		},
	}
	facadeDeployment := &RouterDeployment{
		GatewayName: "internal-gateway-service",
		Affinity:    affinity,
		CloudTopologies: []utils.CloudTopology{
			{
				TopologyKey:       "topology.kubernetes.io/zone",
				MaxSkew:           &maxSkew,
				MinDomains:        &minDomains,
				WhenUnsatisfiable: &whenDoNotSchedule,
				MatchLabelKeys:    []string{"pod-template-hash"},
			},
			{
				TopologyKey:       "kubernetes.io/hostname",
				MaxSkew:           &maxSkew,
				MinDomains:        &minDomains,
				WhenUnsatisfiable: &whenScheduleAnyway,
			},
		},
	}

	kubDeployment := facadeDeployment.GetDeployment()
	assert.Equal(t, affinity, kubDeployment.Spec.Template.Spec.Affinity)

	zoneConstraint := kubDeployment.Spec.Template.Spec.TopologySpreadConstraints[0]
	assert.Equal(t, int32(2), *zoneConstraint.MinDomains)
	assert.Equal(t, []string{"pod-template-hash"}, zoneConstraint.MatchLabelKeys)

	hostnameConstraint := kubDeployment.Spec.Template.Spec.TopologySpreadConstraints[1]
	assert.Nil(t, hostnameConstraint.MinDomains)
}

func TestTopologySpreadSkipsInvalidMinDomainsAndNameMatchLabelKey(t *testing.T) {
	os.Setenv("LOG_LEVEL", "info")
	configloader.Init(configloader.EnvPropertySource())

	negativeMinDomains := int32(-1)
	maxSkew := int32(1)
	whenDoNotSchedule := string(corev1.DoNotSchedule)
	facadeDeployment := &RouterDeployment{
		GatewayName: "internal-gateway-service",
		CloudTopologies: []utils.CloudTopology{
			{
				TopologyKey:       "topology.kubernetes.io/zone",
				MaxSkew:           &maxSkew,
				MinDomains:        &negativeMinDomains,
				WhenUnsatisfiable: &whenDoNotSchedule,
				MatchLabelKeys:    []string{"name", "pod-template-hash"},
			},
		},
	}

	constraint := facadeDeployment.GetDeployment().Spec.Template.Spec.TopologySpreadConstraints[0]
	assert.Nil(t, constraint.MinDomains)
	assert.Equal(t, []string{"pod-template-hash"}, constraint.MatchLabelKeys)
}
