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

func TestDeploymentAffinityAndTopologySpreadConstraints(t *testing.T) {
	t.Setenv("LOG_LEVEL", "info")
	configloader.Init(configloader.EnvPropertySource())

	const gatewayName = "internal-gateway-service"
	affinity := &corev1.Affinity{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{{
				LabelSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"name": gatewayName}},
				TopologyKey:   "topology.kubernetes.io/zone",
			}},
		},
	}
	constraint := utils.CloudTopology{
		TopologyKey:       "topology.kubernetes.io/zone",
		MaxSkew:           utils.GetPointer(int32(2)),
		MinDomains:        utils.GetPointer(int32(3)),
		WhenUnsatisfiable: utils.GetPointer(string(corev1.ScheduleAnyway)),
		MatchLabelKeys:    []string{"name", "pod-template-hash"},
	}
	deployment := RouterDeployment{
		GatewayName:     gatewayName,
		Affinity:        affinity,
		CloudTopologies: []utils.CloudTopology{constraint},
	}
	podSpec := deployment.GetDeployment().Spec.Template.Spec

	assert.Equal(t, affinity, podSpec.Affinity)
	assert.Equal(t, []corev1.TopologySpreadConstraint{{
		TopologyKey:       "topology.kubernetes.io/zone",
		MaxSkew:           2,
		MinDomains:        utils.GetPointer(int32(3)),
		WhenUnsatisfiable: corev1.ScheduleAnyway,
		MatchLabelKeys:    []string{"name", "pod-template-hash"},
		LabelSelector:     &metav1.LabelSelector{MatchLabels: map[string]string{"name": gatewayName}},
	}}, podSpec.TopologySpreadConstraints)
}

func TestTopologySpreadConstraintOptionalFields(t *testing.T) {
	topology := utils.CloudTopology{
		TopologyKey:       "kubernetes.io/hostname",
		MaxSkew:           utils.GetPointer(int32(1)),
		WhenUnsatisfiable: utils.GetPointer(string(corev1.DoNotSchedule)),
	}
	withExplicitValues := topology
	withExplicitValues.MinDomains = utils.GetPointer(int32(0))
	withExplicitValues.MatchLabelKeys = []string{}

	deployment := RouterDeployment{
		GatewayName:     "internal-gateway-service",
		CloudTopologies: []utils.CloudTopology{topology, withExplicitValues},
	}
	constraints := deployment.getTopologySpreadConstraints()

	assert.Nil(t, constraints[0].MinDomains)
	assert.Nil(t, constraints[0].MatchLabelKeys)
	assert.Equal(t, utils.GetPointer(int32(0)), constraints[1].MinDomains)
	assert.Equal(t, []string{}, constraints[1].MatchLabelKeys)
}

func TestGetSecurityContextByPlatform(t *testing.T) {
	t.Setenv("LOG_LEVEL", "info")
	configloader.Init(configloader.EnvPropertySource())

	tests := []struct {
		name              string
		platform          string
		expectedRunAsUser *int64
	}{
		{
			name:              "kubernetes sets runAsUser and runAsGroup",
			platform:          string(utils.Kubernetes),
			expectedRunAsUser: utils.GetPointer(int64(10001)),
		},
		{
			name:     "openshift leaves runAsUser and runAsGroup to SCC",
			platform: string(utils.Openshift),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setPlatformForTest(t, tt.platform)

			deployment := (&RouterDeployment{ReadOnlyContainerEnabled: true}).GetDeployment()
			securityContext := deployment.Spec.Template.Spec.Containers[0].SecurityContext

			if tt.expectedRunAsUser == nil {
				assert.Nil(t, securityContext.RunAsUser)
				assert.Nil(t, securityContext.RunAsGroup)
			} else {
				assert.NotNil(t, securityContext.RunAsUser)
				assert.Equal(t, *tt.expectedRunAsUser, *securityContext.RunAsUser)
				assert.NotNil(t, securityContext.RunAsGroup)
				assert.Equal(t, *tt.expectedRunAsUser, *securityContext.RunAsGroup)
			}

			assert.NotNil(t, securityContext.RunAsNonRoot)
			assert.True(t, *securityContext.RunAsNonRoot)
			assert.NotNil(t, securityContext.ReadOnlyRootFilesystem)
			assert.True(t, *securityContext.ReadOnlyRootFilesystem)
			assert.NotNil(t, securityContext.AllowPrivilegeEscalation)
			assert.False(t, *securityContext.AllowPrivilegeEscalation)
			assert.Equal(t, &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault}, securityContext.SeccompProfile)
			assert.Equal(t, &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}}, securityContext.Capabilities)
		})
	}
}

func setPlatformForTest(t *testing.T, platform string) {
	t.Helper()

	platformBefore, platformSet := os.LookupEnv("PAAS_PLATFORM")
	versionBefore, versionSet := os.LookupEnv("PAAS_VERSION")
	os.Setenv("PAAS_PLATFORM", platform)
	os.Setenv("PAAS_VERSION", "v1.23.0")
	utils.ReloadPlatform()

	t.Cleanup(func() {
		if platformSet {
			os.Setenv("PAAS_PLATFORM", platformBefore)
		} else {
			os.Unsetenv("PAAS_PLATFORM")
		}
		if versionSet {
			os.Setenv("PAAS_VERSION", versionBefore)
		} else {
			os.Unsetenv("PAAS_VERSION")
		}
		utils.ReloadPlatform()
	})
}
