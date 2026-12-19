package utils

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/api/facade"
	facadeV1Alpha "github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/api/facade/v1alpha"
	customerrors "github.com/netcracker/qubership-core-facade-operator/facade-operator-service/v2/pkg/errors"
	errs "github.com/netcracker/qubership-core-lib-go-error-handling/v3/errors"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func TestGetInt32EnvValueOrDefault(t *testing.T) {
	defer os.Unsetenv("test_env")
	defaultValue := int32(100500)

	result := GetInt32EnvValueOrDefault("test_env", defaultValue)
	assert.Equal(t, defaultValue, result)

	os.Setenv("test_env", "1")
	result = GetInt32EnvValueOrDefault("test_env", defaultValue)
	assert.Equal(t, int32(1), result)

	os.Setenv("test_env", "null")
	result = GetInt32EnvValueOrDefault("test_env", defaultValue)
	assert.Equal(t, defaultValue, result)

	os.Setenv("test_env", "NotInt32")
	result = GetInt32EnvValueOrDefault("test_env", defaultValue)
	assert.Equal(t, defaultValue, result)
}

func TestConvertToInt32(t *testing.T) {
	//success cases
	result, err := ConvertToInt32(int(1))
	assert.Nil(t, err)
	assert.Equal(t, int32(1), result)

	result, err = ConvertToInt32(int32(1))
	assert.Nil(t, err)
	assert.Equal(t, int32(1), result)

	result, err = ConvertToInt32(int64(1))
	assert.Nil(t, err)
	assert.Equal(t, int32(1), result)

	result, err = ConvertToInt32("1")
	assert.Nil(t, err)
	assert.Equal(t, int32(1), result)

	//error cases
	result, err = ConvertToInt32("1aaaaaa")
	assert.NotNil(t, err)
	assert.Equal(t, int32(0), result)
	assert.Equal(t, customerrors.InitParamsValidationError, err.(*errs.ErrCodeError).ErrorCode)
	assert.Equal(t, "Can not convert string value '1aaaaaa' to int32", err.(*errs.ErrCodeError).Detail)

	result, err = ConvertToInt32(LastAppliedCr{})
	assert.NotNil(t, err)
	assert.Equal(t, int32(0), result)
	assert.Equal(t, customerrors.InitParamsValidationError, err.(*errs.ErrCodeError).ErrorCode)
	assert.Equal(t, "Can not convert 'utils.LastAppliedCr' type to 'int32'", err.(*errs.ErrCodeError).Detail)
}

func TestJsonMarshalAndUnmarshal(t *testing.T) {
	lastAppliedCr := LastAppliedCr{
		ApiVersion: "testVersion",
		Kind:       "testKind",
		Name:       "testName",
	}
	lastAppliedResultMarshaled, err := JsonMarshal(lastAppliedCr)
	assert.Nil(t, err)
	assert.NotNil(t, lastAppliedResultMarshaled)

	lastAppliedResultUnmarshaled, err := JsonUnmarshal[LastAppliedCr](lastAppliedResultMarshaled)
	assert.Nil(t, err)
	assert.NotNil(t, lastAppliedResultUnmarshaled)
	assert.Equal(t, lastAppliedCr.ApiVersion, lastAppliedResultUnmarshaled.ApiVersion)
	assert.Equal(t, lastAppliedCr.Kind, lastAppliedResultUnmarshaled.Kind)
	assert.Equal(t, lastAppliedCr.Name, lastAppliedResultUnmarshaled.Name)
}

func TestGetValueOrDefault(t *testing.T) {
	value := "test1"
	defaultValue := "test2"

	result := GetValueOrDefault(value, defaultValue)
	assert.Equal(t, value, result)

	result = GetValueOrDefault("", defaultValue)
	assert.Equal(t, defaultValue, result)
}

func TestGetResourceRequirements(t *testing.T) {
	facadeService := &facadeV1Alpha.FacadeService{
		ObjectMeta: metav1.ObjectMeta{
			Name: "1",
		},
		Spec: facade.FacadeServiceSpec{
			MasterConfiguration: false,
			Replicas:            int32(1),
			Port:                8080,
			Env: facade.FacadeServiceEnv{
				FacadeGatewayCpuLimit:      "1m",
				FacadeGatewayCpuRequest:    "2m",
				FacadeGatewayMemoryLimit:   "3Mi",
				FacadeGatewayMemoryRequest: "3Mi",
			},
			Gateway: "deployment2",
		},
	}
	resource := GetResourceRequirements(context.Background(), facadeService)
	assert.Equal(t, facadeService.Spec.Env.FacadeGatewayMemoryLimit, resource.Limits.Memory().String())
	assert.Equal(t, facadeService.Spec.Env.FacadeGatewayMemoryRequest, resource.Requests.Memory().String())
	assert.Equal(t, facadeService.Spec.Env.FacadeGatewayCpuLimit, resource.Limits.Cpu().String())
	assert.Equal(t, facadeService.Spec.Env.FacadeGatewayCpuRequest, resource.Requests.Cpu().String())
}

func TestGetResourceRequirements_CpuIntAndEmptyStr(t *testing.T) {
	defaultFacadeGatewayCpuRequest := "500m"
	reflect.ValueOf(&DefaultFacadeGatewayCpuRequest).Elem().SetString(defaultFacadeGatewayCpuRequest)
	facadeService := &facadeV1Alpha.FacadeService{
		ObjectMeta: metav1.ObjectMeta{
			Name: "1",
		},
		Spec: facade.FacadeServiceSpec{
			MasterConfiguration: false,
			Replicas:            int32(1),
			Port:                8080,
			Env: facade.FacadeServiceEnv{
				FacadeGatewayCpuLimit:      1,
				FacadeGatewayCpuRequest:    "",
				FacadeGatewayMemoryLimit:   "3Mi",
				FacadeGatewayMemoryRequest: "3Mi",
			},
			Gateway: "deployment2",
		},
	}
	resource := GetResourceRequirements(context.Background(), facadeService)
	assert.Equal(t, fmt.Sprintf("%v", facadeService.Spec.Env.FacadeGatewayCpuLimit), resource.Limits.Cpu().String())
	assert.Equal(t, defaultFacadeGatewayCpuRequest, resource.Requests.Cpu().String())
}

func TestGetResourceRequirementsEgressGatewayMinimumDefaultMemory1(t *testing.T) {
	reflect.ValueOf(&DefaultFacadeGatewayMemoryLimit).Elem().SetString("32Mi")
	reflect.ValueOf(&DefaultFacadeGatewayMemoryRequest).Elem().SetString("32Mi")
	minimumEgressGatewayMemoryLimit := strconv.Itoa(MinimumEgressGatewayMemoryLimitInt) + "Mi"
	minimumEgressGatewayMemoryRequest := strconv.Itoa(MinimumEgressGatewayMemoryRequestInt) + "Mi"
	facadeService := &facadeV1Alpha.FacadeService{
		ObjectMeta: metav1.ObjectMeta{
			Name: "egress-gateway",
		},
		Spec: facade.FacadeServiceSpec{
			MasterConfiguration: false,
			Replicas:            int32(1),
			Port:                8080,
			Env: facade.FacadeServiceEnv{
				FacadeGatewayCpuLimit:   "1m",
				FacadeGatewayCpuRequest: "2m",
			},
		},
	}
	resource := GetResourceRequirements(context.Background(), facadeService)
	assert.Equal(t, minimumEgressGatewayMemoryLimit, resource.Limits.Memory().String())
	assert.Equal(t, minimumEgressGatewayMemoryRequest, resource.Requests.Memory().String())
}

func TestGetResourceRequirementsEgressGatewayMinimumDefaultMemory2(t *testing.T) {
	var defaultFacadeGatewayMemoryLimit = "128Mi"
	var defaultFacadeGatewayMemoryRequest = "128Mi"
	reflect.ValueOf(&DefaultFacadeGatewayMemoryLimit).Elem().SetString(defaultFacadeGatewayMemoryLimit)
	reflect.ValueOf(&DefaultFacadeGatewayMemoryRequest).Elem().SetString(defaultFacadeGatewayMemoryRequest)
	facadeService := &facadeV1Alpha.FacadeService{
		ObjectMeta: metav1.ObjectMeta{
			Name: "egress-gateway",
		},
		Spec: facade.FacadeServiceSpec{
			MasterConfiguration: false,
			Replicas:            int32(1),
			Port:                8080,
			Env: facade.FacadeServiceEnv{
				FacadeGatewayCpuLimit:   "1m",
				FacadeGatewayCpuRequest: "2m",
			},
		},
	}
	resource := GetResourceRequirements(context.Background(), facadeService)
	assert.Equal(t, defaultFacadeGatewayMemoryLimit, resource.Limits.Memory().String())
	assert.Equal(t, defaultFacadeGatewayMemoryRequest, resource.Requests.Memory().String())
}

func TestGetResourceRequirementsEgressGatewayMinimumDefaultMemory3(t *testing.T) {
	var defaultFacadeGatewayMemoryLimit = "128Mi"
	var defaultFacadeGatewayMemoryRequest = "128Mi"
	reflect.ValueOf(&DefaultFacadeGatewayMemoryRequest).Elem().SetString(defaultFacadeGatewayMemoryRequest)
	reflect.ValueOf(&DefaultFacadeGatewayMemoryLimit).Elem().SetString(defaultFacadeGatewayMemoryLimit)
	facadeService := &facadeV1Alpha.FacadeService{
		ObjectMeta: metav1.ObjectMeta{
			Name: "egress-gateway",
		},
		Spec: facade.FacadeServiceSpec{
			MasterConfiguration: false,
			Replicas:            int32(1),
			Port:                8080,
			Env: facade.FacadeServiceEnv{
				FacadeGatewayCpuLimit:      "1m",
				FacadeGatewayCpuRequest:    "2m",
				FacadeGatewayMemoryLimit:   "3Mi",
				FacadeGatewayMemoryRequest: "3Mi",
			},
		},
	}
	resource := GetResourceRequirements(context.Background(), facadeService)
	assert.Equal(t, facadeService.Spec.Env.FacadeGatewayMemoryLimit, resource.Limits.Memory().String())
	assert.Equal(t, facadeService.Spec.Env.FacadeGatewayMemoryRequest, resource.Requests.Memory().String())
}

func TestGetResourceRequirementsCoreEgressGatewayMinimumMemory(t *testing.T) {
	reflect.ValueOf(&DefaultFacadeGatewayMemoryLimit).Elem().SetString("32Mi")
	reflect.ValueOf(&DefaultFacadeGatewayMemoryRequest).Elem().SetString("32Mi")
	minimumEgressGatewayMemoryLimit := strconv.Itoa(MinimumEgressGatewayMemoryLimitInt) + "Mi"
	minimumEgressGatewayMemoryRequest := strconv.Itoa(MinimumEgressGatewayMemoryRequestInt) + "Mi"
	facadeService := &facadeV1Alpha.FacadeService{
		ObjectMeta: metav1.ObjectMeta{
			Name: "core-egress-gateway",
		},
		Spec: facade.FacadeServiceSpec{
			MasterConfiguration: false,
			Replicas:            int32(1),
			Port:                8080,
			Env: facade.FacadeServiceEnv{
				FacadeGatewayCpuLimit:   "1m",
				FacadeGatewayCpuRequest: "2m",
			},
		},
	}
	resource := GetResourceRequirements(context.Background(), facadeService)
	assert.Equal(t, minimumEgressGatewayMemoryLimit, resource.Limits.Memory().String())
	assert.Equal(t, minimumEgressGatewayMemoryRequest, resource.Requests.Memory().String())
}

func TestGetBoolEnvValueOrDefault(t *testing.T) {
	envName := "TEST"
	defaultValue := false

	os.Setenv(envName, "12345")
	defer os.Unsetenv(envName)

	value := GetBoolEnvValueOrDefault(envName, defaultValue)
	assert.Equal(t, defaultValue, value)

	os.Setenv(envName, "")
	value = GetBoolEnvValueOrDefault(envName, defaultValue)
	assert.Equal(t, defaultValue, value)

	os.Setenv(envName, "true")
	value = GetBoolEnvValueOrDefault(envName, defaultValue)
	assert.Equal(t, true, value)
}

func TestStringToIntValueOrDefault(t *testing.T) {
	value := StringToIntValueOrDefault(context.Background(), "", 15)
	assert.Equal(t, 15, value)

	value = StringToIntValueOrDefault(context.Background(), "null", 15)
	assert.Equal(t, 15, value)

	value = StringToIntValueOrDefault(context.Background(), "6", 15)
	assert.Equal(t, 6, value)

	value = StringToIntValueOrDefault(context.Background(), "6s", 15)
	assert.Equal(t, 15, value)
}

func TestGetCloudTopologies(t *testing.T) {
	original := CloudTopologiesJsonBase64
	t.Cleanup(func() { CloudTopologiesJsonBase64 = original })

	t.Run("defaults omitted fields and preserves supplied values", func(t *testing.T) {
		payload := `[{"topologyKey":"topology.kubernetes.io/zone","maxSkew":2,"whenUnsatisfiable":"ScheduleAnyway","minDomains":3,"matchLabelKeys":["name","pod-template-hash"]},{"topologyKey":"kubernetes.io/hostname"},{"topologyKey":"example.com/rack","maxSkew":0,"whenUnsatisfiable":""}]`
		CloudTopologiesJsonBase64 = base64.StdEncoding.EncodeToString([]byte(payload))

		assert.Equal(t, []CloudTopology{
			{
				TopologyKey:       "topology.kubernetes.io/zone",
				MaxSkew:           GetPointer(int32(2)),
				WhenUnsatisfiable: GetPointer(string(corev1.ScheduleAnyway)),
				MinDomains:        GetPointer(int32(3)),
				MatchLabelKeys:    []string{"name", "pod-template-hash"},
			},
			{TopologyKey: "kubernetes.io/hostname", MaxSkew: GetPointer(int32(1)), WhenUnsatisfiable: GetPointer(string(corev1.ScheduleAnyway))},
			{TopologyKey: "example.com/rack", MaxSkew: GetPointer(int32(0)), WhenUnsatisfiable: GetPointer("")},
		}, GetCloudTopologies(context.Background()))
	})

	t.Run("rejects the list when topologyKey is missing or empty", func(t *testing.T) {
		for _, payload := range []string{
			`[{"topologyKey":"kubernetes.io/hostname"},{"maxSkew":2}]`,
			`[{"topologyKey":""}]`,
		} {
			CloudTopologiesJsonBase64 = base64.StdEncoding.EncodeToString([]byte(payload))
			assert.Nil(t, GetCloudTopologies(context.Background()), "payload: %s", payload)
		}
	})

	t.Run("empty configuration", func(t *testing.T) {
		CloudTopologiesJsonBase64 = ""
		assert.Nil(t, GetCloudTopologies(context.Background()))
	})

	t.Run("malformed payload", func(t *testing.T) {
		CloudTopologiesJsonBase64 = "not-base64"
		assert.Nil(t, GetCloudTopologies(context.Background()))

		CloudTopologiesJsonBase64 = base64.StdEncoding.EncodeToString([]byte("not-json"))
		assert.Nil(t, GetCloudTopologies(context.Background()))
	})
}

func TestGetGatewayAffinity(t *testing.T) {
	GatewayAffinityJsonBase64 = ""
	assert.Nil(t, GetGatewayAffinity(context.Background(), "internal-gateway-service"))

	// {"podAntiAffinity":{"requiredDuringSchedulingIgnoredDuringExecution":[{"labelSelector":{"matchLabels":{"name":"SERVICE_NAME"}},"topologyKey":"topology.kubernetes.io/zone"}]}}
	GatewayAffinityJsonBase64 = "eyJwb2RBbnRpQWZmaW5pdHkiOnsicmVxdWlyZWREdXJpbmdTY2hlZHVsaW5nSWdub3JlZER1cmluZ0V4ZWN1dGlvbiI6W3sibGFiZWxTZWxlY3RvciI6eyJtYXRjaExhYmVscyI6eyJuYW1lIjoiU0VSVklDRV9OQU1FIn19LCJ0b3BvbG9neUtleSI6InRvcG9sb2d5Lmt1YmVybmV0ZXMuaW8vem9uZSJ9XX19"
	affinity := GetGatewayAffinity(context.Background(), "internal-gateway-service")
	assert.NotNil(t, affinity)
	assert.NotNil(t, affinity.PodAntiAffinity)
	assert.Equal(t, "internal-gateway-service", affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution[0].LabelSelector.MatchLabels["name"])
	assert.Equal(t, "topology.kubernetes.io/zone", affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution[0].TopologyKey)

	GatewayAffinityJsonBase64 = "not-base64"
	assert.Nil(t, GetGatewayAffinity(context.Background(), "internal-gateway-service"))
}

func TestMergeOwnerReferences(t *testing.T) {
	r1 := metav1.OwnerReference{
		Name: "Ref1",
		UID:  types.UID("1111"),
	}
	r2 := metav1.OwnerReference{
		Name: "Ref2",
		UID:  types.UID("2222"),
	}
	r3 := metav1.OwnerReference{
		Name: "Ref3",
		UID:  types.UID("3333"),
	}

	array1 := []metav1.OwnerReference{r1, r2}
	array2 := []metav1.OwnerReference{r2, r3}
	array3 := []metav1.OwnerReference{r1, r2, r3}
	array4 := []metav1.OwnerReference{}

	mergedReferences := MergeOwnerReferences(array1, array2)
	assert.Equal(t, array3, mergedReferences)

	mergedReferences = MergeOwnerReferences(array1, array4)
	assert.Equal(t, array1, mergedReferences)

	mergedReferences = MergeOwnerReferences(array4, array2)
	assert.Equal(t, array2, mergedReferences)
}

func TestFilterOutFacadeOwnerReferences(t *testing.T) {
	facadeServiceRef := metav1.OwnerReference{
		APIVersion: "netcracker.com/v1alpha",
		Kind:       "FacadeService",
		Name:       "egress-gateway",
	}
	gatewayV1Ref := metav1.OwnerReference{
		APIVersion: "core.netcracker.com/v1",
		Kind:       "Gateway",
		Name:       "some-gateway",
	}
	istioGatewayRef := metav1.OwnerReference{
		APIVersion: "gateway.networking.k8s.io/v1",
		Kind:       "Gateway",
		Name:       "egress-gateway",
	}
	deploymentRef := metav1.OwnerReference{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       "some-deployment",
	}

	tests := []struct {
		name     string
		input    []metav1.OwnerReference
		expected []metav1.OwnerReference
	}{
		{
			name:     "FacadeService ref is stripped",
			input:    []metav1.OwnerReference{facadeServiceRef},
			expected: nil,
		},
		{
			name:     "core.netcracker.com Gateway ref is stripped",
			input:    []metav1.OwnerReference{gatewayV1Ref},
			expected: nil,
		},
		{
			name:     "istio gateway.networking.k8s.io ref is kept",
			input:    []metav1.OwnerReference{istioGatewayRef},
			expected: []metav1.OwnerReference{istioGatewayRef},
		},
		{
			name:     "apps Deployment ref is kept",
			input:    []metav1.OwnerReference{deploymentRef},
			expected: []metav1.OwnerReference{deploymentRef},
		},
		{
			name:     "mixed: facade refs stripped, others kept",
			input:    []metav1.OwnerReference{facadeServiceRef, gatewayV1Ref, istioGatewayRef, deploymentRef},
			expected: []metav1.OwnerReference{istioGatewayRef, deploymentRef},
		},
		{
			name:     "empty input returns nil",
			input:    []metav1.OwnerReference{},
			expected: nil,
		},
		{
			name:     "nil input returns nil",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterOutFacadeOwnerReferences(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
