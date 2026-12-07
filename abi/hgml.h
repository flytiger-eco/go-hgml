/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * ---------------------------------------------------------------------------
 * hgml.h — clean-room C declarations of the T-Head SAIL HGML management ABI.
 *
 * This header is an INDEPENDENT clean-room reproduction (Apache-2.0) of the
 * libhgml.so ABI so the Go binding can rely on the library's own struct
 * layouts instead of re-deriving them by hand. ABI facts (constant values,
 * struct layouts and function signatures) were verified against the T-Head
 * PPU SDK (API 13) and the real libhgml.so exports;
 * no proprietary notice or text is redistributed here. Documentation comments
 * are omitted; refer to the HGML SDK reference for semantics.
 *
 * Coverage: the function declarations below are the 331 symbols that are both
 * exported by the shipped libhgml.so and declared in the T-Head SAIL SDK
 * header (API 13). The SDK header is API 13 while the shipped library exports
 * an API 12 surface; ~69 API-13 declarations are not exported by this library
 * and are intentionally not reproduced. The 19 exported-but-undocumented
 * symbols are deferred and not declared (specific interfaces not enumerated).
 * ---------------------------------------------------------------------------
 */
#ifndef __HGML_H__
#define __HGML_H__

#include <stdbool.h>

#ifdef __cplusplus
extern "C" {
#endif

#define HGML_API_VERSION            13
#define HGML_API_VERSION_STR       "13"

#define HGML_STRUCT_VERSION(data, ver) (unsigned int)(sizeof(hgml ## data ## _v ## ver ## _t) | \
                                                              (ver << 24U))

#define HGML_VALUE_NOT_AVAILABLE (-1)

typedef struct hgmlDevice_st* hgmlDevice_t;

#define HGML_DEVICE_PCI_BUS_ID_BUFFER_SIZE      (32 - 4)

#define HGML_DEVICE_PCI_BUS_ID_BUFFER_V2_SIZE   16

typedef struct hgmlPciInfo_st
{
    char busIdLegacy[HGML_DEVICE_PCI_BUS_ID_BUFFER_V2_SIZE];
    unsigned int domain;
    unsigned int bus;
    unsigned int device;
    unsigned int pciDeviceId;

    unsigned int pciSubSystemId;

    char busId[HGML_DEVICE_PCI_BUS_ID_BUFFER_SIZE];

    union
    {
        unsigned int globalPpuId;
        unsigned int snicProtoType;
    };
} hgmlPciInfo_t;

#define HGML_DEVICE_PCI_BUS_ID_LEGACY_FMT           "%04X:%02X:%02X.%01X"

#define HGML_DEVICE_PCI_BUS_ID_FMT                  "%08X:%02X:%02X.%01X"

#define HGML_DEVICE_PCI_BUS_ID_FMT_ARGS(pciInfo)    (pciInfo)->domain, \
                                                    (pciInfo)->bus,    \
                                                    (pciInfo)->device

typedef struct hgmlEccErrorCounts_st
{
    unsigned long long l1Cache;
    unsigned long long l2Cache;
    unsigned long long deviceMemory;
    unsigned long long registerFile;
} hgmlEccErrorCounts_t;

typedef struct hgmlUtilization_st
{
    unsigned int gpu;
    unsigned int memory;
} hgmlUtilization_t;

typedef struct hgmlMemory_st
{
    unsigned long long total;
    unsigned long long free;
    unsigned long long used;

} hgmlMemory_t;

typedef struct hgmlMemory_v2_st
{
    unsigned int version;
    unsigned long long total;
    unsigned long long reserved;
    unsigned long long free;
    unsigned long long used;
} hgmlMemory_v2_t;

#define hgmlMemory_v2 HGML_STRUCT_VERSION(Memory, 2)

typedef struct hgmlBAR1Memory_st
{
    unsigned long long bar1Total;
    unsigned long long bar1Free;
    unsigned long long bar1Used;
}hgmlBAR1Memory_t;

typedef struct hgmlProcessInfo_v1_st
{
    unsigned int        pid;
    unsigned long long  usedGpuMemory;

} hgmlProcessInfo_v1_t;

typedef struct hgmlProcessInfo_v2_st
{
    unsigned int        pid;
    unsigned long long  usedGpuMemory;

    unsigned int        gpuInstanceId;

    unsigned int        computeInstanceId;

} hgmlProcessInfo_v2_t, hgmlProcessInfo_t;

typedef struct
{
    unsigned int        pid;
    unsigned long long  usedGpuMemory;

    unsigned int        gpuInstanceId;

    unsigned int        computeInstanceId;

    unsigned long long  usedGpuCcProtectedMemory;
} hgmlProcessDetail_v1_t;

typedef struct
{
    unsigned int           version;
    unsigned int           mode;
    unsigned int           numProcArrayEntries;
    hgmlProcessDetail_v1_t *procArray;
} hgmlProcessDetailList_v1_t;

typedef hgmlProcessDetailList_v1_t hgmlProcessDetailList_t;

#define hgmlProcessDetailList_v1 HGML_STRUCT_VERSION(ProcessDetailList, 1)

typedef struct hgmlDeviceAttributes_st
{
    unsigned int multiprocessorCount;
    unsigned int sharedCopyEngineCount;
    unsigned int sharedDecoderCount;
    unsigned int sharedEncoderCount;
    unsigned int sharedJpegCount;
    unsigned int sharedOfaCount;
    unsigned int gpuInstanceSliceCount;
    unsigned int computeInstanceSliceCount;
    unsigned long long memorySizeMB;
} hgmlDeviceAttributes_t;

typedef struct
{
    unsigned int isC2cEnabled;
} hgmlC2cModeInfo_v1_t;

#define hgmlC2cModeInfo_v1 HGML_STRUCT_VERSION(C2cModeInfo, 1)

typedef struct hgmlRowRemapperHistogramValues_st
{
    unsigned int max;
    unsigned int high;
    unsigned int partial;
    unsigned int low;
    unsigned int none;
} hgmlRowRemapperHistogramValues_t;

typedef enum hgmlBridgeChipType_enum
{
    HGML_BRIDGE_CHIP_PLX = 0,
    HGML_BRIDGE_CHIP_BRO4 = 1
}hgmlBridgeChipType_t;

#define HGML_ICNLINK_MAX_LINKS 32

typedef enum hgmlIcnLinkUtilizationCountUnits_enum
{
    HGML_ICNLINK_COUNTER_UNIT_CYCLES =  0,
    HGML_ICNLINK_COUNTER_UNIT_PACKETS = 1,
    HGML_ICNLINK_COUNTER_UNIT_BYTES   = 2,
    HGML_ICNLINK_COUNTER_UNIT_RESERVED = 3,

    HGML_ICNLINK_COUNTER_UNIT_COUNT
} hgmlIcnLinkUtilizationCountUnits_t;

typedef enum hgmlIcnLinkUtilizationCountPktTypes_enum
{
    HGML_ICNLINK_COUNTER_PKTFILTER_NOP        = 0x1,
    HGML_ICNLINK_COUNTER_PKTFILTER_READ       = 0x2,
    HGML_ICNLINK_COUNTER_PKTFILTER_WRITE      = 0x4,
    HGML_ICNLINK_COUNTER_PKTFILTER_RATOM      = 0x8,
    HGML_ICNLINK_COUNTER_PKTFILTER_NRATOM     = 0x10,
    HGML_ICNLINK_COUNTER_PKTFILTER_FLUSH      = 0x20,
    HGML_ICNLINK_COUNTER_PKTFILTER_RESPDATA   = 0x40,
    HGML_ICNLINK_COUNTER_PKTFILTER_RESPNODATA = 0x80,
    HGML_ICNLINK_COUNTER_PKTFILTER_ALL        = 0xFF
} hgmlIcnLinkUtilizationCountPktTypes_t;

typedef struct hgmlIcnLinkUtilizationControl_st
{
    hgmlIcnLinkUtilizationCountUnits_t units;
    hgmlIcnLinkUtilizationCountPktTypes_t pktfilter;
} hgmlIcnLinkUtilizationControl_t;

typedef enum hgmlIcnLinkCapability_enum
{
    HGML_ICNLINK_CAP_P2P_SUPPORTED = 0,
    HGML_ICNLINK_CAP_SYSMEM_ACCESS = 1,
    HGML_ICNLINK_CAP_P2P_ATOMICS   = 2,
    HGML_ICNLINK_CAP_SYSMEM_ATOMICS= 3,
    HGML_ICNLINK_CAP_SLI_BRIDGE    = 4,
    HGML_ICNLINK_CAP_VALID         = 5,

    HGML_ICNLINK_CAP_COUNT
} hgmlIcnLinkCapability_t;

typedef enum hgmlIcnLinkErrorCounter_enum
{
    HGML_ICNLINK_ERROR_DL_REPLAY   = 0,
    HGML_ICNLINK_ERROR_DL_RECOVERY = 1,
    HGML_ICNLINK_ERROR_DL_CRC_FLIT = 2,
    HGML_ICNLINK_ERROR_DL_CRC_DATA = 3,
    HGML_ICNLINK_ERROR_DL_ECC_DATA = 4,

    HGML_ICNLINK_ERROR_COUNT
} hgmlIcnLinkErrorCounter_t;

typedef enum hgmlIntIcnLinkDeviceType_enum
{
    HGML_ICNLINK_DEVICE_TYPE_PPU     = 0x00,
    HGML_ICNLINK_DEVICE_TYPE_SWITCH  = 0x02,
    HGML_ICNLINK_DEVICE_TYPE_UNKNOWN = 0xFF
} hgmlIntIcnLinkDeviceType_t;

typedef enum hgmlGpuLevel_enum
{
    HGML_TOPOLOGY_INTERNAL           = 0,
    HGML_TOPOLOGY_SINGLE             = 10,
    HGML_TOPOLOGY_MULTIPLE           = 20,
    HGML_TOPOLOGY_HOSTBRIDGE         = 30,
    HGML_TOPOLOGY_NODE               = 40,
    HGML_TOPOLOGY_SYSTEM             = 50

} hgmlGpuTopologyLevel_t;

#define HGML_TOPOLOGY_CPU HGML_TOPOLOGY_NODE

typedef enum hgmlGpuP2PStatus_enum
{
    HGML_P2P_STATUS_OK     = 0,
    HGML_P2P_STATUS_CHIPSET_NOT_SUPPORTED,
    HGML_P2P_STATUS_GPU_NOT_SUPPORTED,
    HGML_P2P_STATUS_IOH_TOPOLOGY_NOT_SUPPORTED,
    HGML_P2P_STATUS_DISABLED_BY_REGKEY,
    HGML_P2P_STATUS_NOT_SUPPORTED,
    HGML_P2P_STATUS_UNKNOWN

} hgmlGpuP2PStatus_t;

typedef enum hgmlGpuP2PCapsIndex_enum
{
    HGML_P2P_CAPS_INDEX_READ = 0,
    HGML_P2P_CAPS_INDEX_WRITE,
    HGML_P2P_CAPS_INDEX_ICNLINK,
    HGML_P2P_CAPS_INDEX_ATOMICS,
    HGML_P2P_CAPS_INDEX_PROP,
    HGML_P2P_CAPS_INDEX_UNKNOWN
}hgmlGpuP2PCapsIndex_t;

#define HGML_MAX_PHYSICAL_BRIDGE                         (128)

typedef struct hgmlBridgeChipInfo_st
{
    hgmlBridgeChipType_t type;
    unsigned int fwVersion;
}hgmlBridgeChipInfo_t;

typedef struct hgmlBridgeChipHierarchy_st
{
    unsigned char  bridgeCount;
    hgmlBridgeChipInfo_t bridgeChipInfo[HGML_MAX_PHYSICAL_BRIDGE];
}hgmlBridgeChipHierarchy_t;

typedef enum hgmlSamplingType_enum
{
    HGML_TOTAL_POWER_SAMPLES        = 0,
    HGML_GPU_UTILIZATION_SAMPLES    = 1,
    HGML_MEMORY_UTILIZATION_SAMPLES = 2,
    HGML_ENC_UTILIZATION_SAMPLES    = 3,
    HGML_DEC_UTILIZATION_SAMPLES    = 4,
    HGML_PROCESSOR_CLK_SAMPLES      = 5,
    HGML_MEMORY_CLK_SAMPLES         = 6,
    HGML_MODULE_POWER_SAMPLES       = 7,

    HGML_SAMPLINGTYPE_COUNT
} hgmlSamplingType_t;

typedef enum hgmlPcieUtilCounter_enum
{
    HGML_PCIE_UTIL_TX_BYTES             = 0,
    HGML_PCIE_UTIL_RX_BYTES             = 1,

    HGML_PCIE_UTIL_COUNT
} hgmlPcieUtilCounter_t;

typedef enum hgmlValueType_enum
{
    HGML_VALUE_TYPE_DOUBLE = 0,
    HGML_VALUE_TYPE_UNSIGNED_INT = 1,
    HGML_VALUE_TYPE_UNSIGNED_LONG = 2,
    HGML_VALUE_TYPE_UNSIGNED_LONG_LONG = 3,
    HGML_VALUE_TYPE_SIGNED_LONG_LONG = 4,
    HGML_VALUE_TYPE_SIGNED_INT = 5,

    HGML_VALUE_TYPE_COUNT
}hgmlValueType_t;

typedef union hgmlValue_st
{
    double dVal;
    int siVal;
    unsigned int uiVal;
    unsigned long ulVal;
    unsigned long long ullVal;
    signed long long sllVal;
    unsigned short usVal;
}hgmlValue_t;

typedef struct hgmlSample_st
{
    unsigned long long timeStamp;
    hgmlValue_t sampleValue;
}hgmlSample_t;

typedef enum hgmlPerfPolicyType_enum
{
    HGML_PERF_POLICY_POWER = 0,
    HGML_PERF_POLICY_THERMAL = 1,
    HGML_PERF_POLICY_SYNC_BOOST = 2,
    HGML_PERF_POLICY_BOARD_LIMIT = 3,
    HGML_PERF_POLICY_LOW_UTILIZATION = 4,
    HGML_PERF_POLICY_RELIABILITY = 5,

    HGML_PERF_POLICY_TOTAL_APP_CLOCKS = 10,
    HGML_PERF_POLICY_TOTAL_BASE_CLOCKS = 11,

    HGML_PERF_POLICY_COUNT
}hgmlPerfPolicyType_t;

typedef struct hgmlViolationTime_st
{
    unsigned long long referenceTime;
    unsigned long long violationTime;
} hgmlViolationTime_t;

#define HGML_MAX_THERMAL_SENSORS_PER_GPU  3

typedef enum
{
    HGML_THERMAL_TARGET_NONE          = 0,
    HGML_THERMAL_TARGET_UNKNOWN       = -1,
} hgmlThermalTarget_t;

typedef enum
{
    HGML_THERMAL_CONTROLLER_NONE = 0,
    HGML_THERMAL_CONTROLLER_UNKNOWN = -1,
} hgmlThermalController_t;

typedef struct
{
    unsigned int   count;
    struct
    {
        hgmlThermalController_t controller;
        int defaultMinTemp;
        int defaultMaxTemp;
        int currentTemp;
        hgmlThermalTarget_t target;
    } sensor[HGML_MAX_THERMAL_SENSORS_PER_GPU];

} hgmlGpuThermalSettings_t;

typedef enum hgmlEnableState_enum
{
    HGML_FEATURE_DISABLED    = 0,
    HGML_FEATURE_ENABLED     = 1
} hgmlEnableState_t;

#define hgmlFlagDefault     0x00

#define hgmlFlagForce       0x01

typedef enum hgmlBrandType_enum
{
    HGML_BRAND_UNKNOWN     = 0,
    HGML_BRAND_ZHENWU      = 14,

    HGML_BRAND_COUNT
} hgmlBrandType_t;

typedef enum hgmlTemperatureThresholds_enum
{
    HGML_TEMPERATURE_THRESHOLD_SHUTDOWN      = 0,

    HGML_TEMPERATURE_THRESHOLD_SLOWDOWN      = 1,

    HGML_TEMPERATURE_THRESHOLD_MEM_MAX       = 2,

    HGML_TEMPERATURE_THRESHOLD_GPU_MAX       = 3,

    HGML_TEMPERATURE_THRESHOLD_ACOUSTIC_MIN  = 4,

    HGML_TEMPERATURE_THRESHOLD_ACOUSTIC_CURR = 5,

    HGML_TEMPERATURE_THRESHOLD_ACOUSTIC_MAX  = 6,

    HGML_TEMPERATURE_THRESHOLD_COUNT
} hgmlTemperatureThresholds_t;

typedef enum hgmlTemperatureSensors_enum
{
    HGML_TEMPERATURE_GPU      = 0,

    HGML_TEMPERATURE_COUNT
} hgmlTemperatureSensors_t;

typedef enum hgmlComputeMode_enum
{
    HGML_COMPUTEMODE_DEFAULT           = 0,
    HGML_COMPUTEMODE_EXCLUSIVE_THREAD  = 1,
    HGML_COMPUTEMODE_PROHIBITED        = 2,
    HGML_COMPUTEMODE_EXCLUSIVE_PROCESS = 3,

    HGML_COMPUTEMODE_COUNT
} hgmlComputeMode_t;

#define MAX_CLK_DOMAINS                 32

typedef struct hgmlClkMonFaultInfo_struct {

    unsigned int   clkApiDomain;

    unsigned int   clkDomainFaultMask;
} hgmlClkMonFaultInfo_t;

typedef struct hgmlClkMonStatus_status {

    unsigned int  bGlobalStatus;

    unsigned int   clkMonListSize;

    hgmlClkMonFaultInfo_t clkMonList[MAX_CLK_DOMAINS];
} hgmlClkMonStatus_t;

#define hgmlEccBitType_t hgmlMemoryErrorType_t

#define HGML_SINGLE_BIT_ECC HGML_MEMORY_ERROR_TYPE_CORRECTED

#define HGML_DOUBLE_BIT_ECC HGML_MEMORY_ERROR_TYPE_UNCORRECTED

typedef enum hgmlMemoryErrorType_enum
{

    HGML_MEMORY_ERROR_TYPE_CORRECTED = 0,

    HGML_MEMORY_ERROR_TYPE_UNCORRECTED = 1,

    HGML_MEMORY_ERROR_TYPE_COUNT

} hgmlMemoryErrorType_t;

typedef enum hgmlEccCounterType_enum
{
    HGML_VOLATILE_ECC      = 0,
    HGML_AGGREGATE_ECC     = 1,

    HGML_ECC_COUNTER_TYPE_COUNT
} hgmlEccCounterType_t;

typedef enum hgmlClockType_enum
{
    HGML_CLOCK_GRAPHICS  = 0,
    HGML_CLOCK_SM        = 1,
    HGML_CLOCK_MEM       = 2,
    HGML_CLOCK_VIDEO     = 3,

    HGML_CLOCK_COUNT
} hgmlClockType_t;

typedef enum hgmlClockId_enum
{
    HGML_CLOCK_ID_CURRENT            = 0,
    HGML_CLOCK_ID_APP_CLOCK_TARGET   = 1,
    HGML_CLOCK_ID_APP_CLOCK_DEFAULT  = 2,
    HGML_CLOCK_ID_CUSTOMER_BOOST_MAX = 3,

    HGML_CLOCK_ID_COUNT
} hgmlClockId_t;

typedef enum hgmlDriverModel_enum
{
    HGML_DRIVER_LINUX = 0xff
} hgmlDriverModel_t;

#define HGML_MAX_GPU_PERF_PSTATES 16

typedef enum hgmlPStates_enum
{
    HGML_PSTATE_0               = 0,
    HGML_PSTATE_1               = 1,
    HGML_PSTATE_2               = 2,
    HGML_PSTATE_3               = 3,
    HGML_PSTATE_4               = 4,
    HGML_PSTATE_5               = 5,
    HGML_PSTATE_6               = 6,
    HGML_PSTATE_7               = 7,
    HGML_PSTATE_8               = 8,
    HGML_PSTATE_9               = 9,
    HGML_PSTATE_10              = 10,
    HGML_PSTATE_11              = 11,
    HGML_PSTATE_12              = 12,
    HGML_PSTATE_13              = 13,
    HGML_PSTATE_14              = 14,
    HGML_PSTATE_15              = 15,
    HGML_PSTATE_UNKNOWN         = 32
} hgmlPstates_t;

typedef enum hgmlGom_enum
{
    HGML_GOM_ALL_ON                    = 0,

    HGML_GOM_COMPUTE                   = 1,

    HGML_GOM_LOW_DP                    = 2

} hgmlGpuOperationMode_t;

typedef enum hgmlInforomObject_enum
{
    HGML_INFOROM_OEM            = 0,
    HGML_INFOROM_ECC            = 1,
    HGML_INFOROM_POWER          = 2,

    HGML_INFOROM_COUNT
} hgmlInforomObject_t;

typedef enum hgmlReturn_enum
{

    HGML_SUCCESS = 0,
    HGML_ERROR_UNINITIALIZED = 1,
    HGML_ERROR_INVALID_ARGUMENT = 2,
    HGML_ERROR_NOT_SUPPORTED = 3,
    HGML_ERROR_NO_PERMISSION = 4,
    HGML_ERROR_ALREADY_INITIALIZED = 5,
    HGML_ERROR_NOT_FOUND = 6,
    HGML_ERROR_INSUFFICIENT_SIZE = 7,
    HGML_ERROR_INSUFFICIENT_POWER = 8,
    HGML_ERROR_DRIVER_NOT_LOADED = 9,
    HGML_ERROR_TIMEOUT = 10,
    HGML_ERROR_IRQ_ISSUE = 11,
    HGML_ERROR_LIBRARY_NOT_FOUND = 12,
    HGML_ERROR_FUNCTION_NOT_FOUND = 13,
    HGML_ERROR_CORRUPTED_INFOROM = 14,
    HGML_ERROR_GPU_IS_LOST = 15,
    HGML_ERROR_RESET_REQUIRED = 16,
    HGML_ERROR_OPERATING_SYSTEM = 17,
    HGML_ERROR_LIB_RM_VERSION_MISMATCH = 18,
    HGML_ERROR_IN_USE = 19,
    HGML_ERROR_MEMORY = 20,
    HGML_ERROR_NO_DATA = 21,
    HGML_ERROR_VGPU_ECC_NOT_SUPPORTED = 22,
    HGML_ERROR_INSUFFICIENT_RESOURCES = 23,
    HGML_ERROR_FREQ_NOT_SUPPORTED = 24,
    HGML_ERROR_ARGUMENT_VERSION_MISMATCH = 25,
    HGML_ERROR_DEPRECATED  = 26,
    HGML_ERROR_NOT_READY = 27,
    HGML_ERROR_GPU_NOT_FOUND = 28,
    HGML_ERROR_UNKNOWN = 999
} hgmlReturn_t;

typedef enum hgmlMemoryLocation_enum
{
    HGML_MEMORY_LOCATION_L1_CACHE        = 0,
    HGML_MEMORY_LOCATION_L2_CACHE        = 1,
    HGML_MEMORY_LOCATION_DRAM            = 2,
    HGML_MEMORY_LOCATION_DEVICE_MEMORY   = 2,
    HGML_MEMORY_LOCATION_REGISTER_FILE   = 3,
    HGML_MEMORY_LOCATION_TEXTURE_MEMORY  = 4,
    HGML_MEMORY_LOCATION_TEXTURE_SHM     = 5,
    HGML_MEMORY_LOCATION_CBU             = 6,
    HGML_MEMORY_LOCATION_SRAM            = 7,

    HGML_MEMORY_LOCATION_COUNT
} hgmlMemoryLocation_t;

typedef enum hgmlPageRetirementCause_enum
{
    HGML_PAGE_RETIREMENT_CAUSE_MULTIPLE_SINGLE_BIT_ECC_ERRORS = 0,
    HGML_PAGE_RETIREMENT_CAUSE_DOUBLE_BIT_ECC_ERROR = 1,

    HGML_PAGE_RETIREMENT_CAUSE_COUNT
} hgmlPageRetirementCause_t;

typedef enum hgmlRestrictedAPI_enum
{
    HGML_RESTRICTED_API_SET_APPLICATION_CLOCKS = 0,

    HGML_RESTRICTED_API_SET_AUTO_BOOSTED_CLOCKS = 1,

    HGML_RESTRICTED_API_COUNT
} hgmlRestrictedAPI_t;

typedef enum hgmlGpuVirtualizationMode {
    HGML_GPU_VIRTUALIZATION_MODE_NONE = 0,
    HGML_GPU_VIRTUALIZATION_MODE_PASSTHROUGH = 1,
    HGML_GPU_VIRTUALIZATION_MODE_VGPU = 2,
    HGML_GPU_VIRTUALIZATION_MODE_HOST_VGPU = 3,
    HGML_GPU_VIRTUALIZATION_MODE_HOST_VSGA = 4
} hgmlGpuVirtualizationMode_t;

typedef enum hgmlHostVgpuMode_enum
{
    HGML_HOST_VGPU_MODE_NON_SRIOV    = 0,
    HGML_HOST_VGPU_MODE_SRIOV        = 1
} hgmlHostVgpuMode_t;

typedef enum hgmlVgpuVmIdType {
    HGML_VGPU_VM_ID_DOMAIN_ID = 0,
    HGML_VGPU_VM_ID_UUID = 1
} hgmlVgpuVmIdType_t;

typedef enum hgmlVgpuGuestInfoState_enum
{
    HGML_VGPU_INSTANCE_GUEST_INFO_STATE_UNINITIALIZED = 0,
    HGML_VGPU_INSTANCE_GUEST_INFO_STATE_INITIALIZED   = 1
} hgmlVgpuGuestInfoState_t;

typedef enum hgmlVgpuCapability_enum
{
    HGML_VGPU_CAP_ICNLINK_P2P                   = 0,
    HGML_VGPU_CAP_GPUDIRECT                     = 1,
    HGML_VGPU_CAP_MULTI_VGPU_EXCLUSIVE          = 2,
    HGML_VGPU_CAP_EXCLUSIVE_TYPE                = 3,
    HGML_VGPU_CAP_EXCLUSIVE_SIZE                = 4,

    HGML_VGPU_CAP_COUNT
} hgmlVgpuCapability_t;

typedef enum hgmlVgpuDriverCapability_enum
{
    HGML_VGPU_DRIVER_CAP_HETEROGENEOUS_MULTI_VGPU = 0,

    HGML_VGPU_DRIVER_CAP_COUNT
} hgmlVgpuDriverCapability_t;

typedef enum hgmlDeviceVgpuCapability_enum
{
    HGML_DEVICE_VGPU_CAP_FRACTIONAL_MULTI_VGPU            = 0,
    HGML_DEVICE_VGPU_CAP_HETEROGENEOUS_TIMESLICE_PROFILES = 1,
    HGML_DEVICE_VGPU_CAP_HETEROGENEOUS_TIMESLICE_SIZES    = 2,
    HGML_DEVICE_VGPU_CAP_READ_DEVICE_BUFFER_BW            = 3,
    HGML_DEVICE_VGPU_CAP_WRITE_DEVICE_BUFFER_BW           = 4,

    HGML_DEVICE_VGPU_CAP_COUNT
} hgmlDeviceVgpuCapability_t;

#define HGML_VGPU_NAME_BUFFER_SIZE          64

#define INVALID_GPU_INSTANCE_PROFILE_ID     0xFFFFFFFF

#define INVALID_GPU_INSTANCE_ID             0xFFFFFFFF

#define HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION         0:0
#define HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION_NO      0x0
#define HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION_YES     0x1

#define HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION         0:0
#define HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION_NO      0x0
#define HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION_YES     0x1

typedef unsigned int hgmlVgpuTypeId_t;

typedef unsigned int hgmlVgpuInstance_t;

typedef struct hgmlVgpuInstanceUtilizationSample_st
{
    hgmlVgpuInstance_t  vgpuInstance;
    unsigned long long  timeStamp;
    hgmlValue_t         smUtil;
    hgmlValue_t         memUtil;
    hgmlValue_t         encUtil;
    hgmlValue_t         decUtil;
} hgmlVgpuInstanceUtilizationSample_t;

typedef struct hgmlVgpuProcessUtilizationSample_st
{
    hgmlVgpuInstance_t  vgpuInstance;
    unsigned int        pid;
    char                processName[HGML_VGPU_NAME_BUFFER_SIZE];
    unsigned long long  timeStamp;
    unsigned int        smUtil;
    unsigned int        memUtil;
    unsigned int        encUtil;
    unsigned int        decUtil;
} hgmlVgpuProcessUtilizationSample_t;

#define HGML_SUPPORTED_VGPU_SCHEDULER_POLICY_COUNT 3

#define HGML_SCHEDULER_SW_MAX_LOG_ENTRIES 200

typedef union
{
    struct
    {
        unsigned int    avgFactor;
        unsigned int    timeslice;
    } vgpuSchedDataWithARR;

    struct
    {
        unsigned int    timeslice;
    } vgpuSchedData;

} hgmlVgpuSchedulerParams_t;

typedef struct hgmlVgpuSchedulerLogEntries_st
{
    unsigned long long          timestamp;
    unsigned long long          timeRunTotal;
    unsigned long long          timeRun;
    unsigned int                swRunlistId;
    unsigned long long          targetTimeSlice;
    unsigned long long          cumulativePreemptionTime;
} hgmlVgpuSchedulerLogEntry_t;

typedef struct hgmlVgpuSchedulerLog_st
{
    unsigned int                engineId;
    unsigned int                schedulerPolicy;
    unsigned int                arrMode;
    hgmlVgpuSchedulerParams_t   schedulerParams;
    unsigned int                entriesCount;
    hgmlVgpuSchedulerLogEntry_t logEntries[HGML_SCHEDULER_SW_MAX_LOG_ENTRIES];
} hgmlVgpuSchedulerLog_t;

typedef struct hgmlVgpuSchedulerGetState_st
{
    unsigned int                schedulerPolicy;
    unsigned int                arrMode;
    hgmlVgpuSchedulerParams_t   schedulerParams;
} hgmlVgpuSchedulerGetState_t;

typedef union
{
    struct
    {
        unsigned int    avgFactor;
        unsigned int    frequency;
    } vgpuSchedDataWithARR;

    struct
    {
        unsigned int    timeslice;
    } vgpuSchedData;

} hgmlVgpuSchedulerSetParams_t;

typedef struct hgmlVgpuSchedulerSetState_st
{
    unsigned int                    schedulerPolicy;
    unsigned int                    enableARRMode;
    hgmlVgpuSchedulerSetParams_t    schedulerParams;
} hgmlVgpuSchedulerSetState_t;

typedef struct hgmlVgpuSchedulerCapabilities_st
{
    unsigned int        supportedSchedulers[HGML_SUPPORTED_VGPU_SCHEDULER_POLICY_COUNT];
    unsigned int        maxTimeslice;
    unsigned int        minTimeslice;
    unsigned int        isArrModeSupported;
    unsigned int        maxFrequencyForARR;
    unsigned int        minFrequencyForARR;
    unsigned int        maxAvgFactorForARR;
    unsigned int        minAvgFactorForARR;
} hgmlVgpuSchedulerCapabilities_t;

typedef struct hgmlVgpuLicenseExpiry_st
{
    unsigned int    year;
    unsigned short  month;
    unsigned short  day;
    unsigned short  hour;
    unsigned short  min;
    unsigned short  sec;
    unsigned char   status;
} hgmlVgpuLicenseExpiry_t;

typedef struct hgmlVgpuLicenseInfo_st
{
    unsigned char               isLicensed;
    hgmlVgpuLicenseExpiry_t     licenseExpiry;
    unsigned int                currentState;
} hgmlVgpuLicenseInfo_t;

typedef struct hgmlProcessUtilizationSample_st
{
    unsigned int        pid;
    unsigned long long  timeStamp;
    unsigned int        smUtil;
    unsigned int        memUtil;
    unsigned int        encUtil;
    unsigned int        decUtil;
} hgmlProcessUtilizationSample_t;

#define HGML_DEVICE_ARCH_ZHENWU   7

#define HGML_DEVICE_ARCH_UNKNOWN   0xffffffff

typedef unsigned int hgmlDeviceArchitecture_t;

#define HGML_BUS_TYPE_UNKNOWN  0
#define HGML_BUS_TYPE_PCI      1
#define HGML_BUS_TYPE_PCIE     2
#define HGML_BUS_TYPE_FPCI     3
#define HGML_BUS_TYPE_AGP      4

typedef unsigned int hgmlBusType_t;

#define HGML_FAN_POLICY_TEMPERATURE_CONTINOUS_SW 0
#define HGML_FAN_POLICY_MANUAL                   1

typedef unsigned int hgmlFanControlPolicy_t;

#define HGML_POWER_SOURCE_AC         0x00000000
#define HGML_POWER_SOURCE_BATTERY    0x00000001
#define HGML_POWER_SOURCE_UNDERSIZED 0x00000002

typedef unsigned int hgmlPowerSource_t;

#define HGML_PCIE_LINK_MAX_SPEED_INVALID   0x00000000
#define HGML_PCIE_LINK_MAX_SPEED_2500MBPS  0x00000001
#define HGML_PCIE_LINK_MAX_SPEED_5000MBPS  0x00000002
#define HGML_PCIE_LINK_MAX_SPEED_8000MBPS  0x00000003
#define HGML_PCIE_LINK_MAX_SPEED_16000MBPS 0x00000004
#define HGML_PCIE_LINK_MAX_SPEED_32000MBPS 0x00000005
#define HGML_PCIE_LINK_MAX_SPEED_64000MBPS 0x00000006

#define HGML_ADAPTIVE_CLOCKING_INFO_STATUS_DISABLED 0x00000000
#define HGML_ADAPTIVE_CLOCKING_INFO_STATUS_ENABLED  0x00000001

#define HGML_MAX_GPU_UTILIZATIONS 8
typedef enum hgmlGpuUtilizationDomainId_t
{
    HGML_GPU_UTILIZATION_DOMAIN_GPU    = 0,
    HGML_GPU_UTILIZATION_DOMAIN_FB     = 1,
    HGML_GPU_UTILIZATION_DOMAIN_VID    = 2,
    HGML_GPU_UTILIZATION_DOMAIN_BUS    = 3,
} hgmlGpuUtilizationDomainId_t;

typedef struct hgmlGpuDynamicPstatesInfo_st
{
    unsigned int       flags;
    struct
    {
        unsigned int   bIsPresent;
        unsigned int   percentage;
        unsigned int   incThreshold;
        unsigned int   decThreshold;
    } utilization[HGML_MAX_GPU_UTILIZATIONS];
} hgmlGpuDynamicPstatesInfo_t;

#define HGML_FI_DEV_ECC_CURRENT           1
#define HGML_FI_DEV_ECC_PENDING           2

#define HGML_FI_DEV_ECC_SBE_VOL_TOTAL     3
#define HGML_FI_DEV_ECC_DBE_VOL_TOTAL     4
#define HGML_FI_DEV_ECC_SBE_AGG_TOTAL     5
#define HGML_FI_DEV_ECC_DBE_AGG_TOTAL     6

#define HGML_FI_DEV_ECC_SBE_VOL_L1        7
#define HGML_FI_DEV_ECC_DBE_VOL_L1        8
#define HGML_FI_DEV_ECC_SBE_VOL_L2        9
#define HGML_FI_DEV_ECC_DBE_VOL_L2        10
#define HGML_FI_DEV_ECC_SBE_VOL_DEV       11
#define HGML_FI_DEV_ECC_DBE_VOL_DEV       12
#define HGML_FI_DEV_ECC_SBE_VOL_REG       13
#define HGML_FI_DEV_ECC_DBE_VOL_REG       14
#define HGML_FI_DEV_ECC_SBE_VOL_TEX       15
#define HGML_FI_DEV_ECC_DBE_VOL_TEX       16
#define HGML_FI_DEV_ECC_DBE_VOL_CBU       17
#define HGML_FI_DEV_ECC_SBE_AGG_L1        18
#define HGML_FI_DEV_ECC_DBE_AGG_L1        19
#define HGML_FI_DEV_ECC_SBE_AGG_L2        20
#define HGML_FI_DEV_ECC_DBE_AGG_L2        21
#define HGML_FI_DEV_ECC_SBE_AGG_DEV       22
#define HGML_FI_DEV_ECC_DBE_AGG_DEV       23
#define HGML_FI_DEV_ECC_SBE_AGG_REG       24
#define HGML_FI_DEV_ECC_DBE_AGG_REG       25
#define HGML_FI_DEV_ECC_SBE_AGG_TEX       26
#define HGML_FI_DEV_ECC_DBE_AGG_TEX       27
#define HGML_FI_DEV_ECC_DBE_AGG_CBU       28

#define HGML_FI_DEV_RETIRED_SBE           29
#define HGML_FI_DEV_RETIRED_DBE           30
#define HGML_FI_DEV_RETIRED_PENDING       31

#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L0    32
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L1    33
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L2    34
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L3    35
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L4    36
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L5    37
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_TOTAL 38

#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L0    39
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L1    40
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L2    41
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L3    42
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L4    43
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L5    44
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_TOTAL 45

#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L0      46
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L1      47
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L2      48
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L3      49
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L4      50
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L5      51
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_TOTAL   52

#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L0    53
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L1    54
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L2    55
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L3    56
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L4    57
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L5    58
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_TOTAL 59

#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L0     60
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L1     61
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L2     62
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L3     63
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L4     64
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L5     65
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_TOTAL  66

#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L0     67
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L1     68
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L2     69
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L3     70
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L4     71
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L5     72
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_TOTAL  73

#define HGML_FI_DEV_PERF_POLICY_POWER              74
#define HGML_FI_DEV_PERF_POLICY_THERMAL            75
#define HGML_FI_DEV_PERF_POLICY_SYNC_BOOST         76
#define HGML_FI_DEV_PERF_POLICY_BOARD_LIMIT        77
#define HGML_FI_DEV_PERF_POLICY_LOW_UTILIZATION    78
#define HGML_FI_DEV_PERF_POLICY_RELIABILITY        79
#define HGML_FI_DEV_PERF_POLICY_TOTAL_APP_CLOCKS   80
#define HGML_FI_DEV_PERF_POLICY_TOTAL_BASE_CLOCKS  81

#define HGML_FI_DEV_MEMORY_TEMP  82

#define HGML_FI_DEV_TOTAL_ENERGY_CONSUMPTION 83

#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L0     84
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L1     85
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L2     86
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L3     87
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L4     88
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L5     89
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_COMMON 90

#define HGML_FI_DEV_ICNLINK_LINK_COUNT        91

#define HGML_FI_DEV_RETIRED_PENDING_SBE      92
#define HGML_FI_DEV_RETIRED_PENDING_DBE      93

#define HGML_FI_DEV_PCIE_REPLAY_COUNTER             94
#define HGML_FI_DEV_PCIE_REPLAY_ROLLOVER_COUNTER    95

#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L6     96
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L7     97
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L8     98
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L9     99
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L10   100
#define HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L11   101

#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L6    102
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L7    103
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L8    104
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L9    105
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L10   106
#define HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L11   107

#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L6      108
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L7      109
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L8      110
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L9      111
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L10     112
#define HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L11     113

#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L6    114
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L7    115
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L8    116
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L9    117
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L10   118
#define HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L11   119

#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L6     120
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L7     121
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L8     122
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L9     123
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L10    124
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L11    125

#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L6     126
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L7     127
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L8     128
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L9     129
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L10    130
#define HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L11    131

#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L6     132
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L7     133
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L8     134
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L9     135
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L10    136
#define HGML_FI_DEV_ICNLINK_SPEED_MBPS_L11    137

#define HGML_FI_DEV_ICNLINK_THROUGHPUT_DATA_TX      138
#define HGML_FI_DEV_ICNLINK_THROUGHPUT_DATA_RX      139
#define HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_TX       140
#define HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_RX       141

#define HGML_FI_DEV_REMAPPED_COR        142
#define HGML_FI_DEV_REMAPPED_UNC        143
#define HGML_FI_DEV_REMAPPED_PENDING    144
#define HGML_FI_DEV_REMAPPED_FAILURE    145

#define HGML_FI_DEV_ICNLINK_REMOTE_ICNLINK_ID     146

#define HGML_FI_DEV_ICNSWITCH_CONNECTED_LINK_COUNT   147

#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L0    148
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L1    149
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L2    150
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L3    151
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L4    152
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L5    153
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L6    154
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L7    155
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L8    156
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L9    157
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L10   158
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L11   159
#define HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_TOTAL 160

#define HGML_FI_DEV_ICNLINK_ERROR_DL_REPLAY            161
#define HGML_FI_DEV_ICNLINK_ERROR_DL_RECOVERY          162
#define HGML_FI_DEV_ICNLINK_ERROR_DL_CRC               163
#define HGML_FI_DEV_ICNLINK_GET_SPEED                  164
#define HGML_FI_DEV_ICNLINK_GET_STATE                  165
#define HGML_FI_DEV_ICNLINK_GET_VERSION                166

#define HGML_FI_DEV_ICNLINK_GET_POWER_STATE            167
#define HGML_FI_DEV_ICNLINK_GET_POWER_THRESHOLD        168

#define HGML_FI_DEV_PCIE_L0_TO_RECOVERY_COUNTER       169

#define HGML_FI_DEV_C2C_LINK_COUNT                    170
#define HGML_FI_DEV_C2C_LINK_GET_STATUS               171
#define HGML_FI_DEV_C2C_LINK_GET_MAX_BW               172

#define HGML_FI_DEV_PCIE_COUNT_CORRECTABLE_ERRORS     173
#define HGML_FI_DEV_PCIE_COUNT_NAKS_RECEIVED          174
#define HGML_FI_DEV_PCIE_COUNT_RECEIVER_ERROR         175
#define HGML_FI_DEV_PCIE_COUNT_BAD_TLP                176
#define HGML_FI_DEV_PCIE_COUNT_NAKS_SENT              177
#define HGML_FI_DEV_PCIE_COUNT_BAD_DLLP               178
#define HGML_FI_DEV_PCIE_COUNT_NON_FATAL_ERROR        179
#define HGML_FI_DEV_PCIE_COUNT_FATAL_ERROR            180
#define HGML_FI_DEV_PCIE_COUNT_UNSUPPORTED_REQ        181
#define HGML_FI_DEV_PCIE_COUNT_LCRC_ERROR             182
#define HGML_FI_DEV_PCIE_COUNT_LANE_ERROR             183

#define HGML_FI_DEV_IS_RESETLESS_MIG_SUPPORTED        184

#define HGML_FI_DEV_POWER_AVERAGE                     185
#define HGML_FI_DEV_POWER_INSTANT                     186
#define HGML_FI_DEV_POWER_MIN_LIMIT                   187
#define HGML_FI_DEV_POWER_MAX_LIMIT                   188
#define HGML_FI_DEV_POWER_DEFAULT_LIMIT               189
#define HGML_FI_DEV_POWER_CURRENT_LIMIT               190
#define HGML_FI_DEV_ENERGY                            191
#define HGML_FI_DEV_POWER_REQUESTED_LIMIT             192

#define HGML_FI_DEV_TEMPERATURE_SHUTDOWN_TLIMIT       193
#define HGML_FI_DEV_TEMPERATURE_SLOWDOWN_TLIMIT       194
#define HGML_FI_DEV_TEMPERATURE_MEM_MAX_TLIMIT        195
#define HGML_FI_DEV_TEMPERATURE_GPU_MAX_TLIMIT        196

#define HGML_FI_DEV_ICNLINK_CABLE_STATUS              500
#define HGML_FI_DEV_ICNLINK_LANE_WIDTH                501
#define HGML_FI_DEV_ICNLINK_LINKUP_COUNT              502
#define HGML_FI_DEV_ICNLINK_LINKDOWN_COUNT            503
#define HGML_FI_DEV_ICNLINK_FECC_ERROR_COUNT          504
#define HGML_FI_DEV_ICNLINK_FECU_ERROR_COUNT          505
#define HGML_FI_DEV_ICNLINK_PACKET_ERROR_TX           506
#define HGML_FI_DEV_ICNLINK_PACKET_ERROR_RX           507
#define HGML_FI_DEV_ICNLINK_PACKET_TOTAL_TX           508
#define HGML_FI_DEV_ICNLINK_PACKET_TOTAL_RX           509

#define HGML_FI_DEV_CORE_UTILIZATION                  510
#define HGML_FI_DEV_AUTO_RESET_STATUS                 511
#define HGML_FI_DEV_ICNLINK_PHYSICAL_PORT             512
#define HGML_FI_DEV_OVERCLOCKING_MODE                 513
#define HGML_FI_DEV_HBM_VENDOR                        514
#define HGML_FI_DEV_BASE_CLOCK                        515
#define HGML_FI_DEV_REAR_ID                           516

#define HGML_FI_DEV_XID_PPU_RESET                     517
#define HGML_FI_DEV_XID_OS_REBOOT                     518
#define HGML_FI_DEV_XID_COLD_REBOOT                   519

#define HGML_FI_DEV_PCM_ENABLED                       520
#define HGML_FI_DEV_GPM_ENABLED                       521
#define HGML_FI_DEV_TIDE_MODE_STATUS                  522
#define HGML_FI_DEV_MPS_MODE_STATUS                   523

#define HGML_FI_MAX                                   525

typedef struct hgmlFieldValue_st
{
    unsigned int fieldId;
    unsigned int scopeId;
    long long timestamp;
    long long latencyUsec;
    hgmlValueType_t valueType;
    hgmlReturn_t hgmlReturn;
    hgmlValue_t value;
} hgmlFieldValue_t;

typedef struct hgmlUnit_st* hgmlUnit_t;

typedef struct hgmlHwbcEntry_st
{
    unsigned int hwbcId;
    char firmwareVersion[32];
} hgmlHwbcEntry_t;

typedef enum hgmlFanState_enum
{
    HGML_FAN_NORMAL       = 0,
    HGML_FAN_FAILED       = 1
} hgmlFanState_t;

typedef enum hgmlLedColor_enum
{
    HGML_LED_COLOR_GREEN       = 0,
    HGML_LED_COLOR_AMBER       = 1
} hgmlLedColor_t;

typedef struct hgmlLedState_st
{
    char cause[256];
    hgmlLedColor_t color;
} hgmlLedState_t;

typedef struct hgmlUnitInfo_st
{
    char name[96];
    char id[96];
    char serial[96];
    char firmwareVersion[96];
} hgmlUnitInfo_t;

typedef struct hgmlPSUInfo_st
{
    char state[256];
    unsigned int current;
    unsigned int voltage;
    unsigned int power;
} hgmlPSUInfo_t;

typedef struct hgmlUnitFanInfo_st
{
    unsigned int speed;
    hgmlFanState_t state;
} hgmlUnitFanInfo_t;

typedef struct hgmlUnitFanSpeeds_st
{
    hgmlUnitFanInfo_t fans[24];
    unsigned int count;
} hgmlUnitFanSpeeds_t;

typedef struct hgmlEventSet_st* hgmlEventSet_t;

#define hgmlEventTypeSingleBitEccError     0x0000000000000001LL

#define hgmlEventTypeDoubleBitEccError     0x0000000000000002LL

#define hgmlEventTypePState                0x0000000000000004LL

#define hgmlEventTypeXidCriticalError      0x0000000000000008LL

#define hgmlEventTypeClock                 0x0000000000000010LL

#define hgmlEventTypePowerSourceChange     0x0000000000000080LL

#define hgmlEventMigConfigChange           0x0000000000000100LL

#define hgmlEventTypeNone                  0x0000000000000000LL

#define hgmlEventTypeAll (hgmlEventTypeNone    \
        | hgmlEventTypeSingleBitEccError       \
        | hgmlEventTypeDoubleBitEccError       \
        | hgmlEventTypePState                  \
        | hgmlEventTypeClock                   \
        | hgmlEventTypeXidCriticalError        \
        | hgmlEventTypePowerSourceChange       \
        | hgmlEventMigConfigChange             \
        )

typedef struct hgmlEventData_st
{
    hgmlDevice_t        device;
    unsigned long long  eventType;
    unsigned long long  eventData;

    unsigned int        gpuInstanceId;

    unsigned int        computeInstanceId;

} hgmlEventData_t;

#define hgmlClocksEventReasonGpuIdle                   0x0000000000000001LL

#define hgmlClocksEventReasonApplicationsClocksSetting 0x0000000000000002LL

#define hgmlClocksThrottleReasonUserDefinedClocks         hgmlClocksEventReasonApplicationsClocksSetting

#define hgmlClocksEventReasonSwPowerCap                0x0000000000000004LL

#define hgmlClocksThrottleReasonHwSlowdown                0x0000000000000008LL

#define hgmlClocksEventReasonSyncBoost                 0x0000000000000010LL

#define hgmlClocksEventReasonSwThermalSlowdown         0x0000000000000020LL

#define hgmlClocksThrottleReasonHwThermalSlowdown         0x0000000000000040LL

#define hgmlClocksThrottleReasonHwPowerBrakeSlowdown      0x0000000000000080LL

#define hgmlClocksEventReasonDisplayClockSetting       0x0000000000000100LL

#define hgmlClocksEventReasonNone                      0x0000000000000000LL

#define hgmlClocksEventReasonAll (hgmlClocksThrottleReasonNone \
      | hgmlClocksEventReasonGpuIdle                           \
      | hgmlClocksEventReasonApplicationsClocksSetting         \
      | hgmlClocksEventReasonSwPowerCap                        \
      | hgmlClocksThrottleReasonHwSlowdown                        \
      | hgmlClocksEventReasonSyncBoost                         \
      | hgmlClocksEventReasonSwThermalSlowdown                 \
      | hgmlClocksThrottleReasonHwThermalSlowdown                 \
      | hgmlClocksThrottleReasonHwPowerBrakeSlowdown              \
      | hgmlClocksEventReasonDisplayClockSetting               \
)

#define hgmlClocksThrottleReasonGpuIdle                      hgmlClocksEventReasonGpuIdle

#define hgmlClocksThrottleReasonApplicationsClocksSetting    hgmlClocksEventReasonApplicationsClocksSetting

#define hgmlClocksThrottleReasonSyncBoost                    hgmlClocksEventReasonSyncBoost

#define hgmlClocksThrottleReasonSwPowerCap                   hgmlClocksEventReasonSwPowerCap

#define hgmlClocksThrottleReasonSwThermalSlowdown            hgmlClocksEventReasonSwThermalSlowdown

#define hgmlClocksThrottleReasonDisplayClockSetting          hgmlClocksEventReasonDisplayClockSetting

#define hgmlClocksThrottleReasonNone                         hgmlClocksEventReasonNone

#define hgmlClocksThrottleReasonAll                          hgmlClocksEventReasonAll

typedef struct hgmlAccountingStats_st {
    unsigned int gpuUtilization;

    unsigned int memoryUtilization;

    unsigned long long maxMemoryUsage;

    unsigned long long time;

    unsigned long long startTime;

    unsigned int isRunning;

    unsigned int reserved[5];
} hgmlAccountingStats_t;

typedef enum hgmlEncoderQueryType_enum
{
    HGML_ENCODER_QUERY_H264 = 0,
    HGML_ENCODER_QUERY_HEVC = 1,
    HGML_ENCODER_QUERY_AV1  = 2
}hgmlEncoderType_t;

typedef struct hgmlEncoderSessionInfo_st
{
    unsigned int       sessionId;
    unsigned int       pid;
    hgmlVgpuInstance_t vgpuInstance;
    hgmlEncoderType_t  codecType;
    unsigned int       hResolution;
    unsigned int       vResolution;
    unsigned int       averageFps;
    unsigned int       averageLatency;
}hgmlEncoderSessionInfo_t;

typedef enum hgmlFBCSessionType_enum
{
    HGML_FBC_SESSION_TYPE_UNKNOWN = 0,
    HGML_FBC_SESSION_TYPE_TOSYS,
    HGML_FBC_SESSION_TYPE_HGGC,
    HGML_FBC_SESSION_TYPE_VID,
    HGML_FBC_SESSION_TYPE_HWENC
} hgmlFBCSessionType_t;

typedef struct hgmlFBCStats_st
{
    unsigned int      sessionsCount;
    unsigned int      averageFPS;
    unsigned int      averageLatency;
} hgmlFBCStats_t;

#define HGML_HGFBC_SESSION_FLAG_DIFFMAP_ENABLED                0x00000001
#define HGML_HGFBC_SESSION_FLAG_CLASSIFICATIONMAP_ENABLED      0x00000002
#define HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_NO_WAIT      0x00000004
#define HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_INFINITE     0x00000008
#define HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_TIMEOUT      0x00000010

typedef struct hgmlFBCSessionInfo_st
{
    unsigned int          sessionId;
    unsigned int          pid;
    hgmlVgpuInstance_t    vgpuInstance;
    unsigned int          displayOrdinal;
    hgmlFBCSessionType_t  sessionType;
    unsigned int          sessionFlags;
    unsigned int          hMaxResolution;
    unsigned int          vMaxResolution;
    unsigned int          hResolution;
    unsigned int          vResolution;
    unsigned int          averageFPS;
    unsigned int          averageLatency;
} hgmlFBCSessionInfo_t;

typedef enum hgmlDetachGpuState_enum
{
    HGML_DETACH_GPU_KEEP         = 0,
    HGML_DETACH_GPU_REMOVE
} hgmlDetachGpuState_t;

typedef enum hgmlPcieLinkState_enum
{
    HGML_PCIE_LINK_KEEP         = 0,
    HGML_PCIE_LINK_SHUT_DOWN
} hgmlPcieLinkState_t;

#define HGML_CC_SYSTEM_CPU_CAPS_NONE      0
#define HGML_CC_SYSTEM_CPU_CAPS_AMD_SEV   1
#define HGML_CC_SYSTEM_CPU_CAPS_INTEL_TDX 2

#define HGML_CC_SYSTEM_GPUS_CC_NOT_CAPABLE 0
#define HGML_CC_SYSTEM_GPUS_CC_CAPABLE     1

typedef struct hgmlConfComputeSystemCaps_st {
    unsigned int cpuCaps;
    unsigned int gpusCaps;
} hgmlConfComputeSystemCaps_t;

#define HGML_CC_SYSTEM_DEVTOOLS_MODE_OFF 0
#define HGML_CC_SYSTEM_DEVTOOLS_MODE_ON  1

#define HGML_CC_SYSTEM_ENVIRONMENT_UNAVAILABLE 0
#define HGML_CC_SYSTEM_ENVIRONMENT_SIM         1
#define HGML_CC_SYSTEM_ENVIRONMENT_PROD        2

#define HGML_CC_SYSTEM_FEATURE_DISABLED 0
#define HGML_CC_SYSTEM_FEATURE_ENABLED  1

typedef struct hgmlConfComputeSystemState_st {
    unsigned int environment;
    unsigned int ccFeature;
    unsigned int devToolsMode;
} hgmlConfComputeSystemState_t;

typedef struct
hgmlConfComputeMemSizeInfo_st
{
    unsigned long long protectedMemSizeKib;
    unsigned long long unprotectedMemSizeKib;
} hgmlConfComputeMemSizeInfo_t;

#define HGML_CC_ACCEPTING_CLIENT_REQUESTS_FALSE 0
#define HGML_CC_ACCEPTING_CLIENT_REQUESTS_TRUE  1

#define HGML_GPU_CERT_CHAIN_SIZE 0x1000
#define HGML_GPU_ATTESTATION_CERT_CHAIN_SIZE 0x1400

typedef struct hgmlConfComputeGpuCertificate_st {
    unsigned int certChainSize;
    unsigned int attestationCertChainSize;
    unsigned char certChain[HGML_GPU_CERT_CHAIN_SIZE];
    unsigned char attestationCertChain[HGML_GPU_ATTESTATION_CERT_CHAIN_SIZE];
} hgmlConfComputeGpuCertificate_t;

#define HGML_CC_GPU_CEC_NONCE_SIZE 0x20
#define HGML_CC_GPU_ATTESTATION_REPORT_SIZE 0x2000
#define HGML_CC_GPU_CEC_ATTESTATION_REPORT_SIZE 0x1000
#define HGML_CC_CEC_ATTESTATION_REPORT_NOT_PRESENT 0
#define HGML_CC_CEC_ATTESTATION_REPORT_PRESENT 1

typedef struct hgmlConfComputeGpuAttestationReport_st {
    unsigned int isCecAttestationReportPresent;
    unsigned int attestationReportSize;
    unsigned int cecAttestationReportSize;
    unsigned char nonce[HGML_CC_GPU_CEC_NONCE_SIZE];
    unsigned char attestationReport[HGML_CC_GPU_ATTESTATION_REPORT_SIZE];
    unsigned char cecAttestationReport[HGML_CC_GPU_CEC_ATTESTATION_REPORT_SIZE];
} hgmlConfComputeGpuAttestationReport_t;

#define HGML_GPU_FABRIC_UUID_LEN 16

#define HGML_GPU_FABRIC_STATE_NOT_SUPPORTED 0
#define HGML_GPU_FABRIC_STATE_NOT_STARTED   1
#define HGML_GPU_FABRIC_STATE_IN_PROGRESS   2
#define HGML_GPU_FABRIC_STATE_COMPLETED     3

typedef unsigned char hgmlGpuFabricState_t;

typedef struct {
    unsigned char        clusterUuid[HGML_GPU_FABRIC_UUID_LEN];
    hgmlReturn_t         status;
    unsigned int         cliqueId;
    hgmlGpuFabricState_t state;
} hgmlGpuFabricInfo_t;

#define HGML_POWER_SCOPE_GPU     0U
#define HGML_POWER_SCOPE_MODULE  1U
#define HGML_POWER_SCOPE_MEMORY  2U

typedef unsigned char hgmlPowerScopeType_t;

typedef struct
{
    unsigned int         version;
    hgmlPowerScopeType_t powerScope;
    unsigned int         powerValueMw;
} hgmlPowerValue_v2_t;

#define hgmlPowerValue_v2 HGML_STRUCT_VERSION(PowerValue, 2)

#define HGML_INIT_FLAG_NO_GPUS      1
#define HGML_INIT_FLAG_NO_ATTACH    2

hgmlReturn_t hgmlInit_v2(void);

hgmlReturn_t hgmlInitWithFlags(unsigned int flags);

hgmlReturn_t hgmlShutdown(void);

const char* hgmlErrorString(hgmlReturn_t result);

#define HGML_DEVICE_INFOROM_VERSION_BUFFER_SIZE       16

#define HGML_DEVICE_UUID_BUFFER_SIZE                  80

#define HGML_DEVICE_UUID_V2_BUFFER_SIZE               96

#define HGML_DEVICE_PART_NUMBER_BUFFER_SIZE           80

#define HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE        80

#define HGML_SYSTEM_HGML_VERSION_BUFFER_SIZE          80

#define HGML_DEVICE_NAME_BUFFER_SIZE                  64

#define HGML_DEVICE_NAME_V2_BUFFER_SIZE               96
#define HGML_GSP_FIRMWARE_VERSION_BUF_SIZE 0x40

#define HGML_DEVICE_SERIAL_BUFFER_SIZE                30

#define HGML_DEVICE_VBIOS_VERSION_BUFFER_SIZE         32

hgmlReturn_t hgmlSystemGetDriverVersion(char *version, unsigned int length);

hgmlReturn_t hgmlSystemGetHGMLVersion(char *version, unsigned int length);

hgmlReturn_t hgmlSystemGetHggcDriverVersion(int *hggcDriverVersion);

hgmlReturn_t hgmlSystemGetHggcDriverVersion_v2(int *hggcDriverVersion);

#define HGML_HGGC_DRIVER_VERSION_MAJOR(v) ((v)/1000)
#define HGML_HGGC_DRIVER_VERSION_MINOR(v) (((v)%1000)/10)

hgmlReturn_t hgmlSystemGetProcessName(unsigned int pid, char *name, unsigned int length);

hgmlReturn_t hgmlSystemGetHicVersion(unsigned int *hwbcCount, hgmlHwbcEntry_t *hwbcEntries);

hgmlReturn_t hgmlSystemGetTopologyGpuSet(unsigned int cpuNumber, unsigned int *count, hgmlDevice_t *deviceArray);

hgmlReturn_t hgmlUnitGetCount(unsigned int *unitCount);

hgmlReturn_t hgmlUnitGetHandleByIndex(unsigned int index, hgmlUnit_t *unit);

hgmlReturn_t hgmlUnitGetUnitInfo(hgmlUnit_t unit, hgmlUnitInfo_t *info);

hgmlReturn_t hgmlUnitGetLedState(hgmlUnit_t unit, hgmlLedState_t *state);

hgmlReturn_t hgmlUnitGetPsuInfo(hgmlUnit_t unit, hgmlPSUInfo_t *psu);

hgmlReturn_t hgmlUnitGetTemperature(hgmlUnit_t unit, unsigned int type, unsigned int *temp);

hgmlReturn_t hgmlUnitGetFanSpeedInfo(hgmlUnit_t unit, hgmlUnitFanSpeeds_t *fanSpeeds);

hgmlReturn_t hgmlUnitGetDevices(hgmlUnit_t unit, unsigned int *deviceCount, hgmlDevice_t *devices);

hgmlReturn_t hgmlDeviceGetCount_v2(unsigned int *deviceCount);

hgmlReturn_t hgmlDeviceGetAttributes_v2(hgmlDevice_t device, hgmlDeviceAttributes_t *attributes);

hgmlReturn_t hgmlDeviceGetHandleByIndex_v2(unsigned int index, hgmlDevice_t *device);

hgmlReturn_t hgmlDeviceGetHandleBySerial(const char *serial, hgmlDevice_t *device);

hgmlReturn_t hgmlDeviceGetHandleByUUID(const char *uuid, hgmlDevice_t *device);

hgmlReturn_t hgmlDeviceGetHandleByPciBusId_v2(const char *pciBusId, hgmlDevice_t *device);

hgmlReturn_t hgmlDeviceGetName(hgmlDevice_t device, char *name, unsigned int length);

hgmlReturn_t hgmlDeviceGetBrand(hgmlDevice_t device, hgmlBrandType_t *type);

hgmlReturn_t hgmlDeviceGetIndex(hgmlDevice_t device, unsigned int *index);

hgmlReturn_t hgmlDeviceGetSerial(hgmlDevice_t device, char *serial, unsigned int length);

hgmlReturn_t hgmlDeviceGetModuleId(hgmlDevice_t device, unsigned int *moduleId);

hgmlReturn_t hgmlDeviceGetC2cModeInfoV(hgmlDevice_t device, hgmlC2cModeInfo_v1_t *c2cModeInfo);

#define HGML_AFFINITY_SCOPE_NODE     0

#define HGML_AFFINITY_SCOPE_SOCKET   1

typedef unsigned int hgmlAffinityScope_t;

hgmlReturn_t hgmlDeviceGetMemoryAffinity(hgmlDevice_t device, unsigned int nodeSetSize, unsigned long *nodeSet, hgmlAffinityScope_t scope);

hgmlReturn_t hgmlDeviceGetCpuAffinityWithinScope(hgmlDevice_t device, unsigned int cpuSetSize, unsigned long *cpuSet, hgmlAffinityScope_t scope);

hgmlReturn_t hgmlDeviceGetCpuAffinity(hgmlDevice_t device, unsigned int cpuSetSize, unsigned long *cpuSet);

hgmlReturn_t hgmlDeviceSetCpuAffinity(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceClearCpuAffinity(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceGetTopologyCommonAncestor(hgmlDevice_t device1, hgmlDevice_t device2, hgmlGpuTopologyLevel_t *pathInfo);

hgmlReturn_t hgmlDeviceGetTopologyNearestGpus(hgmlDevice_t device, hgmlGpuTopologyLevel_t level, unsigned int *count, hgmlDevice_t *deviceArray);

hgmlReturn_t hgmlDeviceGetP2PStatus(hgmlDevice_t device1, hgmlDevice_t device2, hgmlGpuP2PCapsIndex_t p2pIndex,hgmlGpuP2PStatus_t *p2pStatus);

hgmlReturn_t hgmlDeviceGetUUID(hgmlDevice_t device, char *uuid, unsigned int length);

hgmlReturn_t hgmlDeviceGetMinorNumber(hgmlDevice_t device, unsigned int *minorNumber);

hgmlReturn_t hgmlDeviceGetBoardPartNumber(hgmlDevice_t device, char* partNumber, unsigned int length);

hgmlReturn_t hgmlDeviceGetInforomVersion(hgmlDevice_t device, hgmlInforomObject_t object, char *version, unsigned int length);

hgmlReturn_t hgmlDeviceGetInforomImageVersion(hgmlDevice_t device, char *version, unsigned int length);

hgmlReturn_t hgmlDeviceGetInforomConfigurationChecksum(hgmlDevice_t device, unsigned int *checksum);

hgmlReturn_t hgmlDeviceValidateInforom(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceGetLastBBXFlushTime(hgmlDevice_t device, unsigned long long *timestamp,
                                                   unsigned long *durationUs);

hgmlReturn_t hgmlDeviceGetDisplayMode(hgmlDevice_t device, hgmlEnableState_t *display);

hgmlReturn_t hgmlDeviceGetDisplayActive(hgmlDevice_t device, hgmlEnableState_t *isActive);

hgmlReturn_t hgmlDeviceGetPersistenceMode(hgmlDevice_t device, hgmlEnableState_t *mode);

hgmlReturn_t hgmlDeviceGetPciInfo_v3(hgmlDevice_t device, hgmlPciInfo_t *pci);

hgmlReturn_t hgmlDeviceGetMaxPcieLinkGeneration(hgmlDevice_t device, unsigned int *maxLinkGen);

hgmlReturn_t hgmlDeviceGetGpuMaxPcieLinkGeneration(hgmlDevice_t device, unsigned int *maxLinkGenDevice);

hgmlReturn_t hgmlDeviceGetMaxPcieLinkWidth(hgmlDevice_t device, unsigned int *maxLinkWidth);

hgmlReturn_t hgmlDeviceGetCurrPcieLinkGeneration(hgmlDevice_t device, unsigned int *currLinkGen);

hgmlReturn_t hgmlDeviceGetCurrPcieLinkWidth(hgmlDevice_t device, unsigned int *currLinkWidth);

hgmlReturn_t hgmlDeviceGetPcieThroughput(hgmlDevice_t device, hgmlPcieUtilCounter_t counter, unsigned int *value);

hgmlReturn_t hgmlDeviceGetPcieReplayCounter(hgmlDevice_t device, unsigned int *value);

hgmlReturn_t hgmlDeviceGetClockInfo(hgmlDevice_t device, hgmlClockType_t type, unsigned int *clock);

hgmlReturn_t hgmlDeviceGetMaxClockInfo(hgmlDevice_t device, hgmlClockType_t type, unsigned int *clock);

hgmlReturn_t hgmlDeviceGetGpcClkVfOffset(hgmlDevice_t device, int *offset);

hgmlReturn_t hgmlDeviceGetApplicationsClock(hgmlDevice_t device, hgmlClockType_t clockType, unsigned int *clockMHz);

hgmlReturn_t hgmlDeviceGetDefaultApplicationsClock(hgmlDevice_t device, hgmlClockType_t clockType, unsigned int *clockMHz);

hgmlReturn_t hgmlDeviceGetClock(hgmlDevice_t device, hgmlClockType_t clockType, hgmlClockId_t clockId, unsigned int *clockMHz);

hgmlReturn_t hgmlDeviceGetMaxCustomerBoostClock(hgmlDevice_t device, hgmlClockType_t clockType, unsigned int *clockMHz);

hgmlReturn_t hgmlDeviceGetSupportedMemoryClocks(hgmlDevice_t device, unsigned int *count, unsigned int *clocksMHz);

hgmlReturn_t hgmlDeviceGetSupportedGraphicsClocks(hgmlDevice_t device, unsigned int memoryClockMHz, unsigned int *count, unsigned int *clocksMHz);

hgmlReturn_t hgmlDeviceGetAutoBoostedClocksEnabled(hgmlDevice_t device, hgmlEnableState_t *isEnabled, hgmlEnableState_t *defaultIsEnabled);

hgmlReturn_t hgmlDeviceGetFanSpeed(hgmlDevice_t device, unsigned int *speed);

hgmlReturn_t hgmlDeviceGetFanSpeed_v2(hgmlDevice_t device, unsigned int fan, unsigned int * speed);

hgmlReturn_t hgmlDeviceGetTargetFanSpeed(hgmlDevice_t device, unsigned int fan, unsigned int *targetSpeed);

hgmlReturn_t hgmlDeviceGetMinMaxFanSpeed(hgmlDevice_t device, unsigned int * minSpeed,
                                                 unsigned int * maxSpeed);

hgmlReturn_t hgmlDeviceGetFanControlPolicy_v2(hgmlDevice_t device, unsigned int fan,
                                                      hgmlFanControlPolicy_t *policy);

hgmlReturn_t hgmlDeviceGetNumFans(hgmlDevice_t device, unsigned int *numFans);

hgmlReturn_t hgmlDeviceGetTemperature(hgmlDevice_t device, hgmlTemperatureSensors_t sensorType, unsigned int *temp);

hgmlReturn_t hgmlDeviceGetTemperatureThreshold(hgmlDevice_t device, hgmlTemperatureThresholds_t thresholdType, unsigned int *temp);

hgmlReturn_t hgmlDeviceGetThermalSettings(hgmlDevice_t device, unsigned int sensorIndex, hgmlGpuThermalSettings_t *pThermalSettings);

hgmlReturn_t hgmlDeviceGetPerformanceState(hgmlDevice_t device, hgmlPstates_t *pState);

hgmlReturn_t hgmlDeviceGetCurrentClocksEventReasons(hgmlDevice_t device, unsigned long long *clocksEventReasons);

hgmlReturn_t hgmlDeviceGetCurrentClocksThrottleReasons(hgmlDevice_t device, unsigned long long *clocksThrottleReasons);

hgmlReturn_t hgmlDeviceGetSupportedClocksEventReasons(hgmlDevice_t device, unsigned long long *supportedClocksEventReasons);

hgmlReturn_t hgmlDeviceGetSupportedClocksThrottleReasons(hgmlDevice_t device, unsigned long long *supportedClocksThrottleReasons);

hgmlReturn_t hgmlDeviceGetPowerState(hgmlDevice_t device, hgmlPstates_t *pState);

hgmlReturn_t hgmlDeviceGetDynamicPstatesInfo(hgmlDevice_t device, hgmlGpuDynamicPstatesInfo_t *pDynamicPstatesInfo);

hgmlReturn_t hgmlDeviceGetMemClkVfOffset(hgmlDevice_t device, int *offset);

hgmlReturn_t hgmlDeviceGetMinMaxClockOfPState(hgmlDevice_t device, hgmlClockType_t type, hgmlPstates_t pstate,
                                                      unsigned int *minClockMHz, unsigned int *maxClockMHz);

hgmlReturn_t hgmlDeviceGetSupportedPerformanceStates(hgmlDevice_t device,
                                                             hgmlPstates_t *pstates, unsigned int size);

hgmlReturn_t hgmlDeviceGetGpcClkMinMaxVfOffset(hgmlDevice_t device,
                                                       int *minOffset, int *maxOffset);

hgmlReturn_t hgmlDeviceGetMemClkMinMaxVfOffset(hgmlDevice_t device,
                                                       int *minOffset, int *maxOffset);

hgmlReturn_t hgmlDeviceGetPowerManagementMode(hgmlDevice_t device, hgmlEnableState_t *mode);

hgmlReturn_t hgmlDeviceGetPowerManagementLimit(hgmlDevice_t device, unsigned int *limit);

hgmlReturn_t hgmlDeviceGetPowerManagementLimitConstraints(hgmlDevice_t device, unsigned int *minLimit, unsigned int *maxLimit);

hgmlReturn_t hgmlDeviceGetPowerManagementDefaultLimit(hgmlDevice_t device, unsigned int *defaultLimit);

hgmlReturn_t hgmlDeviceGetPowerUsage(hgmlDevice_t device, unsigned int *power);

hgmlReturn_t hgmlDeviceGetTotalEnergyConsumption(hgmlDevice_t device, unsigned long long *energy);

hgmlReturn_t hgmlDeviceGetEnforcedPowerLimit(hgmlDevice_t device, unsigned int *limit);

hgmlReturn_t hgmlDeviceGetGpuOperationMode(hgmlDevice_t device, hgmlGpuOperationMode_t *current, hgmlGpuOperationMode_t *pending);

hgmlReturn_t hgmlDeviceGetMemoryInfo(hgmlDevice_t device, hgmlMemory_t *memory);
hgmlReturn_t hgmlDeviceGetMemoryInfo_v2(hgmlDevice_t device, hgmlMemory_v2_t *memory);

hgmlReturn_t hgmlDeviceGetComputeMode(hgmlDevice_t device, hgmlComputeMode_t *mode);

hgmlReturn_t hgmlDeviceGetHggcComputeCapability(hgmlDevice_t device, int *major, int *minor);

hgmlReturn_t hgmlDeviceGetEccMode(hgmlDevice_t device, hgmlEnableState_t *current, hgmlEnableState_t *pending);

hgmlReturn_t hgmlDeviceGetDefaultEccMode(hgmlDevice_t device, hgmlEnableState_t *defaultMode);

hgmlReturn_t hgmlDeviceGetBoardId(hgmlDevice_t device, unsigned int *boardId);

hgmlReturn_t hgmlDeviceGetMultiGpuBoard(hgmlDevice_t device, unsigned int *multiGpuBool);

hgmlReturn_t hgmlDeviceGetTotalEccErrors(hgmlDevice_t device, hgmlMemoryErrorType_t errorType, hgmlEccCounterType_t counterType, unsigned long long *eccCounts);

hgmlReturn_t hgmlDeviceGetDetailedEccErrors(hgmlDevice_t device, hgmlMemoryErrorType_t errorType, hgmlEccCounterType_t counterType, hgmlEccErrorCounts_t *eccCounts);

hgmlReturn_t hgmlDeviceGetMemoryErrorCounter(hgmlDevice_t device, hgmlMemoryErrorType_t errorType,
                                                   hgmlEccCounterType_t counterType,
                                                   hgmlMemoryLocation_t locationType, unsigned long long *count);

hgmlReturn_t hgmlDeviceGetUtilizationRates(hgmlDevice_t device, hgmlUtilization_t *utilization);

hgmlReturn_t hgmlDeviceGetEncoderUtilization(hgmlDevice_t device, unsigned int *utilization, unsigned int *samplingPeriodUs);

hgmlReturn_t hgmlDeviceGetEncoderCapacity (hgmlDevice_t device, hgmlEncoderType_t encoderQueryType, unsigned int *encoderCapacity);

hgmlReturn_t hgmlDeviceGetEncoderStats (hgmlDevice_t device, unsigned int *sessionCount,
                                                unsigned int *averageFps, unsigned int *averageLatency);

hgmlReturn_t hgmlDeviceGetEncoderSessions(hgmlDevice_t device, unsigned int *sessionCount, hgmlEncoderSessionInfo_t *sessionInfos);

hgmlReturn_t hgmlDeviceGetDecoderUtilization(hgmlDevice_t device, unsigned int *utilization, unsigned int *samplingPeriodUs);

hgmlReturn_t hgmlDeviceGetJpgUtilization(hgmlDevice_t device, unsigned int *utilization, unsigned int *samplingPeriodUs);

hgmlReturn_t hgmlDeviceGetOfaUtilization(hgmlDevice_t device, unsigned int *utilization, unsigned int *samplingPeriodUs);

hgmlReturn_t hgmlDeviceGetFBCStats(hgmlDevice_t device, hgmlFBCStats_t *fbcStats);

hgmlReturn_t hgmlDeviceGetFBCSessions(hgmlDevice_t device, unsigned int *sessionCount, hgmlFBCSessionInfo_t *sessionInfo);

hgmlReturn_t hgmlDeviceGetDriverModel(hgmlDevice_t device, hgmlDriverModel_t *current, hgmlDriverModel_t *pending);

hgmlReturn_t hgmlDeviceGetVbiosVersion(hgmlDevice_t device, char *version, unsigned int length);

hgmlReturn_t hgmlDeviceGetBridgeChipInfo(hgmlDevice_t device, hgmlBridgeChipHierarchy_t *bridgeHierarchy);

hgmlReturn_t hgmlDeviceGetComputeRunningProcesses_v3(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_t *infos);

hgmlReturn_t hgmlDeviceGetGraphicsRunningProcesses_v3(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_t *infos);

hgmlReturn_t hgmlDeviceGetMPSComputeRunningProcesses_v3(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_t *infos);

hgmlReturn_t hgmlDeviceGetRunningProcessDetailList(hgmlDevice_t device, hgmlProcessDetailList_t *plist);

hgmlReturn_t hgmlDeviceOnSameBoard(hgmlDevice_t device1, hgmlDevice_t device2, int *onSameBoard);

hgmlReturn_t hgmlDeviceGetAPIRestriction(hgmlDevice_t device, hgmlRestrictedAPI_t apiType, hgmlEnableState_t *isRestricted);

hgmlReturn_t hgmlDeviceGetSamples(hgmlDevice_t device, hgmlSamplingType_t type, unsigned long long lastSeenTimeStamp,
        hgmlValueType_t *sampleValType, unsigned int *sampleCount, hgmlSample_t *samples);

hgmlReturn_t hgmlDeviceGetBAR1MemoryInfo(hgmlDevice_t device, hgmlBAR1Memory_t *bar1Memory);

hgmlReturn_t hgmlDeviceGetViolationStatus(hgmlDevice_t device, hgmlPerfPolicyType_t perfPolicyType, hgmlViolationTime_t *violTime);

hgmlReturn_t hgmlDeviceGetIrqNum(hgmlDevice_t device, unsigned int *irqNum);

hgmlReturn_t hgmlDeviceGetNumGpuCores(hgmlDevice_t device, unsigned int *numCores);

hgmlReturn_t hgmlDeviceGetPowerSource(hgmlDevice_t device, hgmlPowerSource_t *powerSource);

hgmlReturn_t hgmlDeviceGetMemoryBusWidth(hgmlDevice_t device, unsigned int *busWidth);

hgmlReturn_t hgmlDeviceGetPcieLinkMaxSpeed(hgmlDevice_t device, unsigned int *maxSpeed);

hgmlReturn_t hgmlDeviceGetPcieSpeed(hgmlDevice_t device, unsigned int *pcieSpeed);

hgmlReturn_t hgmlDeviceGetAdaptiveClockInfoStatus(hgmlDevice_t device, unsigned int *adaptiveClockStatus);

hgmlReturn_t hgmlDeviceGetBusType(hgmlDevice_t device, hgmlBusType_t *type);

hgmlReturn_t hgmlDeviceGetGpuFabricInfo(hgmlDevice_t device, hgmlGpuFabricInfo_t *gpuFabricInfo);

hgmlReturn_t hgmlSystemGetConfComputeCapabilities(hgmlConfComputeSystemCaps_t *capabilities);

hgmlReturn_t hgmlSystemGetConfComputeState(hgmlConfComputeSystemState_t *state);

hgmlReturn_t hgmlDeviceGetConfComputeMemSizeInfo(hgmlDevice_t device, hgmlConfComputeMemSizeInfo_t *memInfo);

hgmlReturn_t hgmlSystemGetConfComputeGpusReadyState(unsigned int *isAcceptingWork);

hgmlReturn_t hgmlDeviceGetConfComputeProtectedMemoryUsage(hgmlDevice_t device, hgmlMemory_t *memory);

hgmlReturn_t hgmlDeviceGetConfComputeGpuCertificate(hgmlDevice_t device,
                                                            hgmlConfComputeGpuCertificate_t *gpuCert);

hgmlReturn_t hgmlDeviceGetConfComputeGpuAttestationReport(hgmlDevice_t device,
                                                                  hgmlConfComputeGpuAttestationReport_t *gpuAtstReport);



hgmlReturn_t hgmlDeviceGetAccountingMode(hgmlDevice_t device, hgmlEnableState_t *mode);

hgmlReturn_t hgmlDeviceGetAccountingStats(hgmlDevice_t device, unsigned int pid, hgmlAccountingStats_t *stats);

hgmlReturn_t hgmlDeviceGetAccountingPids(hgmlDevice_t device, unsigned int *count, unsigned int *pids);

hgmlReturn_t hgmlDeviceGetAccountingBufferSize(hgmlDevice_t device, unsigned int *bufferSize);

hgmlReturn_t hgmlDeviceGetRetiredPages(hgmlDevice_t device, hgmlPageRetirementCause_t cause,
    unsigned int *pageCount, unsigned long long *addresses);

hgmlReturn_t hgmlDeviceGetRetiredPages_v2(hgmlDevice_t device, hgmlPageRetirementCause_t cause,
    unsigned int *pageCount, unsigned long long *addresses, unsigned long long *timestamps);

hgmlReturn_t hgmlDeviceGetRetiredPagesPendingStatus(hgmlDevice_t device, hgmlEnableState_t *isPending);

hgmlReturn_t hgmlDeviceGetRemappedRows(hgmlDevice_t device, unsigned int *corrRows, unsigned int *uncRows,
                                               unsigned int *isPending, unsigned int *failureOccurred);

hgmlReturn_t hgmlDeviceGetRowRemapperHistogram(hgmlDevice_t device, hgmlRowRemapperHistogramValues_t *values);

hgmlReturn_t hgmlDeviceGetArchitecture(hgmlDevice_t device, hgmlDeviceArchitecture_t *arch);

hgmlReturn_t hgmlDeviceGetClkMonStatus(hgmlDevice_t device, hgmlClkMonStatus_t *status);

hgmlReturn_t hgmlDeviceGetProcessUtilization(hgmlDevice_t device, hgmlProcessUtilizationSample_t *utilization,
                                              unsigned int *processSamplesCount, unsigned long long lastSeenTimeStamp);

hgmlReturn_t hgmlUnitSetLedState(hgmlUnit_t unit, hgmlLedColor_t color);

hgmlReturn_t hgmlDeviceSetPersistenceMode(hgmlDevice_t device, hgmlEnableState_t mode);

hgmlReturn_t hgmlDeviceSetComputeMode(hgmlDevice_t device, hgmlComputeMode_t mode);

hgmlReturn_t hgmlDeviceSetEccMode(hgmlDevice_t device, hgmlEnableState_t ecc);

hgmlReturn_t hgmlDeviceClearEccErrorCounts(hgmlDevice_t device, hgmlEccCounterType_t counterType);

hgmlReturn_t hgmlDeviceSetDriverModel(hgmlDevice_t device, hgmlDriverModel_t driverModel, unsigned int flags);

typedef enum hgmlClockLimitId_enum {
    HGML_CLOCK_LIMIT_ID_RANGE_START = 0xffffff00,
    HGML_CLOCK_LIMIT_ID_TDP,
    HGML_CLOCK_LIMIT_ID_UNLIMITED
} hgmlClockLimitId_t;

hgmlReturn_t hgmlDeviceSetGpuLockedClocks(hgmlDevice_t device, unsigned int minGpuClockMHz, unsigned int maxGpuClockMHz);

hgmlReturn_t hgmlDeviceResetGpuLockedClocks(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceSetMemoryLockedClocks(hgmlDevice_t device, unsigned int minMemClockMHz, unsigned int maxMemClockMHz);

hgmlReturn_t hgmlDeviceResetMemoryLockedClocks(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceSetApplicationsClocks(hgmlDevice_t device, unsigned int memClockMHz, unsigned int graphicsClockMHz);

hgmlReturn_t hgmlDeviceResetApplicationsClocks(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceSetAutoBoostedClocksEnabled(hgmlDevice_t device, hgmlEnableState_t enabled);

hgmlReturn_t hgmlDeviceSetDefaultAutoBoostedClocksEnabled(hgmlDevice_t device, hgmlEnableState_t enabled, unsigned int flags);

hgmlReturn_t hgmlDeviceSetDefaultFanSpeed_v2(hgmlDevice_t device, unsigned int fan);

hgmlReturn_t hgmlDeviceSetFanControlPolicy(hgmlDevice_t device, unsigned int fan,
                                                   hgmlFanControlPolicy_t policy);

hgmlReturn_t hgmlDeviceSetTemperatureThreshold(hgmlDevice_t device, hgmlTemperatureThresholds_t thresholdType, int *temp);

hgmlReturn_t hgmlDeviceSetPowerManagementLimit(hgmlDevice_t device, unsigned int limit);

hgmlReturn_t hgmlDeviceSetGpuOperationMode(hgmlDevice_t device, hgmlGpuOperationMode_t mode);

hgmlReturn_t hgmlDeviceSetAPIRestriction(hgmlDevice_t device, hgmlRestrictedAPI_t apiType, hgmlEnableState_t isRestricted);

hgmlReturn_t hgmlDeviceSetFanSpeed_v2(hgmlDevice_t device, unsigned int fan, unsigned int speed);

hgmlReturn_t hgmlDeviceSetGpcClkVfOffset(hgmlDevice_t device, int offset);

hgmlReturn_t hgmlDeviceSetMemClkVfOffset(hgmlDevice_t device, int offset);

hgmlReturn_t hgmlDeviceSetConfComputeUnprotectedMemSize(hgmlDevice_t device, unsigned long long sizeKiB);

hgmlReturn_t hgmlSystemSetConfComputeGpusReadyState(unsigned int isAcceptingWork);

hgmlReturn_t hgmlDeviceSetAccountingMode(hgmlDevice_t device, hgmlEnableState_t mode);

hgmlReturn_t hgmlDeviceClearAccountingPids(hgmlDevice_t device);

hgmlReturn_t hgmlDeviceGetIcnLinkState(hgmlDevice_t device, unsigned int link, hgmlEnableState_t *isActive);

hgmlReturn_t hgmlDeviceGetIcnLinkVersion(hgmlDevice_t device, unsigned int link, unsigned int *version);

hgmlReturn_t hgmlDeviceGetIcnLinkCapability(hgmlDevice_t device, unsigned int link,
                                                   hgmlIcnLinkCapability_t capability, unsigned int *capResult);

hgmlReturn_t hgmlDeviceGetIcnLinkRemotePciInfo_v2(hgmlDevice_t device, unsigned int link, hgmlPciInfo_t *pci);

hgmlReturn_t hgmlDeviceGetIcnLinkErrorCounter(hgmlDevice_t device, unsigned int link,
                                                     hgmlIcnLinkErrorCounter_t counter, unsigned long long *counterValue);

hgmlReturn_t hgmlDeviceResetIcnLinkErrorCounters(hgmlDevice_t device, unsigned int link);

hgmlReturn_t hgmlDeviceSetIcnLinkUtilizationControl(hgmlDevice_t device, unsigned int link, unsigned int counter,
                                                           hgmlIcnLinkUtilizationControl_t *control, unsigned int reset);

hgmlReturn_t hgmlDeviceGetIcnLinkUtilizationControl(hgmlDevice_t device, unsigned int link, unsigned int counter,
                                                           hgmlIcnLinkUtilizationControl_t *control);

hgmlReturn_t hgmlDeviceGetIcnLinkUtilizationCounter(hgmlDevice_t device, unsigned int link, unsigned int counter,
                                                           unsigned long long *rxcounter, unsigned long long *txcounter);

hgmlReturn_t hgmlDeviceFreezeIcnLinkUtilizationCounter (hgmlDevice_t device, unsigned int link,
                                            unsigned int counter, hgmlEnableState_t freeze);

hgmlReturn_t hgmlDeviceResetIcnLinkUtilizationCounter (hgmlDevice_t device, unsigned int link, unsigned int counter);

hgmlReturn_t hgmlDeviceGetIcnLinkRemoteDeviceType(hgmlDevice_t device, unsigned int link, hgmlIntIcnLinkDeviceType_t *pIcnLinkDeviceType);

hgmlReturn_t hgmlEventSetCreate(hgmlEventSet_t *set);

hgmlReturn_t hgmlDeviceRegisterEvents(hgmlDevice_t device, unsigned long long eventTypes, hgmlEventSet_t set);

hgmlReturn_t hgmlDeviceGetSupportedEventTypes(hgmlDevice_t device, unsigned long long *eventTypes);

hgmlReturn_t hgmlEventSetWait_v2(hgmlEventSet_t set, hgmlEventData_t * data, unsigned int timeoutms);

hgmlReturn_t hgmlEventSetFree(hgmlEventSet_t set);

hgmlReturn_t hgmlDeviceModifyDrainState (hgmlPciInfo_t *pciInfo, hgmlEnableState_t newState);

hgmlReturn_t hgmlDeviceQueryDrainState (hgmlPciInfo_t *pciInfo, hgmlEnableState_t *currentState);

hgmlReturn_t hgmlDeviceRemoveGpu_v2(hgmlPciInfo_t *pciInfo, hgmlDetachGpuState_t gpuState, hgmlPcieLinkState_t linkState);

hgmlReturn_t hgmlDeviceDiscoverGpus (hgmlPciInfo_t *pciInfo);

hgmlReturn_t hgmlDeviceGetFieldValues(hgmlDevice_t device, int valuesCount, hgmlFieldValue_t *values);

hgmlReturn_t hgmlDeviceClearFieldValues(hgmlDevice_t device, int valuesCount, hgmlFieldValue_t *values);

hgmlReturn_t hgmlDeviceGetVirtualizationMode(hgmlDevice_t device, hgmlGpuVirtualizationMode_t *pVirtualMode);

hgmlReturn_t hgmlDeviceGetHostVgpuMode(hgmlDevice_t device, hgmlHostVgpuMode_t *pHostVgpuMode);

hgmlReturn_t hgmlDeviceSetVirtualizationMode(hgmlDevice_t device, hgmlGpuVirtualizationMode_t virtualMode);


typedef unsigned int hgmlVgpuProfileId_t;

hgmlReturn_t hgmlGetVgpuDriverCapabilities(hgmlVgpuDriverCapability_t capability, unsigned int *capResult);

hgmlReturn_t hgmlDeviceGetVgpuCapabilities(hgmlDevice_t device, hgmlDeviceVgpuCapability_t capability, unsigned int *capResult);

hgmlReturn_t hgmlDeviceGetSupportedVgpus(hgmlDevice_t device, unsigned int *vgpuCount, hgmlVgpuTypeId_t *vgpuTypeIds);

hgmlReturn_t hgmlDeviceGetCreatableVgpus(hgmlDevice_t device, unsigned int *vgpuCount, hgmlVgpuTypeId_t *vgpuTypeIds);

hgmlReturn_t hgmlDeviceCreateVgpuInstance(hgmlDevice_t device, hgmlVgpuProfileId_t vgpuProfileId, hgmlVgpuInstance_t* vgpuInstance);

hgmlReturn_t hgmlDeviceDestroyVgpuInstance(hgmlVgpuInstance_t vgpuInstance, bool force);

hgmlReturn_t hgmlVgpuTypeGetVgpuProfileId(hgmlVgpuTypeId_t vgpuTypeId, hgmlVgpuProfileId_t* vgpuProfileId);

hgmlReturn_t hgmlVgpuTypeGetRemainingCapacity(hgmlVgpuTypeId_t vgpuTypeId, unsigned int *count);

hgmlReturn_t hgmlVgpuInstanceGetPciInfo(hgmlVgpuInstance_t vgpuInstance, hgmlPciInfo_t *pci);

hgmlReturn_t hgmlVgpuTypeGetClass(hgmlVgpuTypeId_t vgpuTypeId, char *vgpuTypeClass, unsigned int *size);

hgmlReturn_t hgmlVgpuTypeGetName(hgmlVgpuTypeId_t vgpuTypeId, char *vgpuTypeName, unsigned int *size);

hgmlReturn_t hgmlVgpuTypeGetGpuInstanceProfileId(hgmlVgpuTypeId_t vgpuTypeId, unsigned int *gpuInstanceProfileId);

hgmlReturn_t hgmlVgpuTypeGetDeviceID(hgmlVgpuTypeId_t vgpuTypeId, unsigned long long *deviceID, unsigned long long *subsystemID);

hgmlReturn_t hgmlVgpuTypeGetFramebufferSize(hgmlVgpuTypeId_t vgpuTypeId, unsigned long long *fbSize);

hgmlReturn_t hgmlVgpuTypeGetNumDisplayHeads(hgmlVgpuTypeId_t vgpuTypeId, unsigned int *numDisplayHeads);

hgmlReturn_t hgmlVgpuTypeGetResolution(hgmlVgpuTypeId_t vgpuTypeId, unsigned int displayIndex, unsigned int *xdim, unsigned int *ydim);

hgmlReturn_t hgmlVgpuTypeGetLicense(hgmlVgpuTypeId_t vgpuTypeId, char *vgpuTypeLicenseString, unsigned int size);

hgmlReturn_t hgmlVgpuTypeGetFrameRateLimit(hgmlVgpuTypeId_t vgpuTypeId, unsigned int *frameRateLimit);

hgmlReturn_t hgmlVgpuTypeGetMaxInstances(hgmlDevice_t device, hgmlVgpuTypeId_t vgpuTypeId, unsigned int *vgpuInstanceCount);

hgmlReturn_t hgmlVgpuTypeGetMaxInstancesPerVm(hgmlVgpuTypeId_t vgpuTypeId, unsigned int *vgpuInstanceCountPerVm);

hgmlReturn_t hgmlDeviceGetAliveVgpus(hgmlDevice_t device, unsigned int *vgpuCount, hgmlVgpuInstance_t *vgpuInstances);

hgmlReturn_t hgmlDeviceGetActiveVgpus(hgmlDevice_t device, unsigned int *vgpuCount, hgmlVgpuInstance_t *vgpuInstances);

hgmlReturn_t hgmlVgpuInstanceGetVmID(hgmlVgpuInstance_t vgpuInstance, char *vmId, unsigned int size, hgmlVgpuVmIdType_t *vmIdType);

hgmlReturn_t hgmlVgpuInstanceGetUUID(hgmlVgpuInstance_t vgpuInstance, char *uuid, unsigned int size);

hgmlReturn_t hgmlVgpuInstanceGetVmDriverVersion(hgmlVgpuInstance_t vgpuInstance, char* version, unsigned int length);

hgmlReturn_t hgmlVgpuInstanceGetFbUsage(hgmlVgpuInstance_t vgpuInstance, unsigned long long *fbUsage);

hgmlReturn_t hgmlVgpuInstanceGetLicenseStatus(hgmlVgpuInstance_t vgpuInstance, unsigned int *licensed);

hgmlReturn_t hgmlVgpuInstanceGetType(hgmlVgpuInstance_t vgpuInstance, hgmlVgpuTypeId_t *vgpuTypeId);

hgmlReturn_t hgmlVgpuInstanceGetFrameRateLimit(hgmlVgpuInstance_t vgpuInstance, unsigned int *frameRateLimit);

hgmlReturn_t hgmlVgpuInstanceGetEccMode(hgmlVgpuInstance_t vgpuInstance, hgmlEnableState_t *eccMode);

hgmlReturn_t hgmlVgpuInstanceGetEncoderCapacity(hgmlVgpuInstance_t vgpuInstance, unsigned int *encoderCapacity);

hgmlReturn_t hgmlVgpuInstanceSetEncoderCapacity(hgmlVgpuInstance_t vgpuInstance, unsigned int  encoderCapacity);

hgmlReturn_t hgmlVgpuInstanceGetEncoderStats(hgmlVgpuInstance_t vgpuInstance, unsigned int *sessionCount,
                                                     unsigned int *averageFps, unsigned int *averageLatency);

hgmlReturn_t hgmlVgpuInstanceGetEncoderSessions(hgmlVgpuInstance_t vgpuInstance, unsigned int *sessionCount, hgmlEncoderSessionInfo_t *sessionInfo);

hgmlReturn_t hgmlVgpuInstanceGetFBCStats(hgmlVgpuInstance_t vgpuInstance, hgmlFBCStats_t *fbcStats);

hgmlReturn_t hgmlVgpuInstanceGetFBCSessions(hgmlVgpuInstance_t vgpuInstance, unsigned int *sessionCount, hgmlFBCSessionInfo_t *sessionInfo);

hgmlReturn_t hgmlVgpuInstanceGetGpuInstanceId(hgmlVgpuInstance_t vgpuInstance, unsigned int *gpuInstanceId);

hgmlReturn_t hgmlVgpuInstanceGetGpuPciId(hgmlVgpuInstance_t vgpuInstance, char *vgpuPciId, unsigned int *length);

hgmlReturn_t hgmlVgpuTypeGetCapabilities(hgmlVgpuTypeId_t vgpuTypeId, hgmlVgpuCapability_t capability, unsigned int *capResult);

hgmlReturn_t hgmlVgpuInstanceGetMdevUUID(hgmlVgpuInstance_t vgpuInstance, char *mdevUuid, unsigned int size);

typedef struct hgmlVgpuVersion_st
{
    unsigned int minVersion;
    unsigned int maxVersion;
} hgmlVgpuVersion_t;

typedef struct hgmlVgpuMetadata_st
{
    unsigned int             version;
    unsigned int             revision;
    hgmlVgpuGuestInfoState_t guestInfoState;
    char                     guestDriverVersion[HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE];
    char                     hostDriverVersion[HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE];
    unsigned int             reserved[6];
    unsigned int             vgpuVirtualizationCaps;
    unsigned int             guestVgpuVersion;
    unsigned int             opaqueDataSize;
    char                     opaqueData[4];
} hgmlVgpuMetadata_t;

typedef struct hgmlVgpuPgpuMetadata_st
{
    unsigned int            version;
    unsigned int            revision;
    char                    hostDriverVersion[HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE];
    unsigned int            pgpuVirtualizationCaps;
    unsigned int            reserved[5];
    hgmlVgpuVersion_t       hostSupportedVgpuRange;
    unsigned int            opaqueDataSize;
    char                    opaqueData[4];
} hgmlVgpuPgpuMetadata_t;

typedef enum hgmlVgpuVmCompatibility_enum
{
    HGML_VGPU_VM_COMPATIBILITY_NONE         = 0x0,
    HGML_VGPU_VM_COMPATIBILITY_COLD         = 0x1,
    HGML_VGPU_VM_COMPATIBILITY_HIBERNATE    = 0x2,
    HGML_VGPU_VM_COMPATIBILITY_SLEEP        = 0x4,
    HGML_VGPU_VM_COMPATIBILITY_LIVE         = 0x8
} hgmlVgpuVmCompatibility_t;

typedef enum hgmlVgpuPgpuCompatibilityLimitCode_enum
{
    HGML_VGPU_COMPATIBILITY_LIMIT_NONE          = 0x0,
    HGML_VGPU_COMPATIBILITY_LIMIT_HOST_DRIVER   = 0x1,
    HGML_VGPU_COMPATIBILITY_LIMIT_GUEST_DRIVER  = 0x2,
    HGML_VGPU_COMPATIBILITY_LIMIT_GPU           = 0x4,
    HGML_VGPU_COMPATIBILITY_LIMIT_OTHER         = 0x80000000
} hgmlVgpuPgpuCompatibilityLimitCode_t;

typedef struct hgmlVgpuPgpuCompatibility_st
{
    hgmlVgpuVmCompatibility_t               vgpuVmCompatibility;
    hgmlVgpuPgpuCompatibilityLimitCode_t    compatibilityLimitCode;
} hgmlVgpuPgpuCompatibility_t;

hgmlReturn_t hgmlVgpuInstanceGetMetadata(hgmlVgpuInstance_t vgpuInstance, hgmlVgpuMetadata_t *vgpuMetadata, unsigned int *bufferSize);

hgmlReturn_t hgmlDeviceGetVgpuMetadata(hgmlDevice_t device, hgmlVgpuPgpuMetadata_t *pgpuMetadata, unsigned int *bufferSize);

hgmlReturn_t hgmlGetVgpuCompatibility(hgmlVgpuMetadata_t *vgpuMetadata, hgmlVgpuPgpuMetadata_t *pgpuMetadata, hgmlVgpuPgpuCompatibility_t *compatibilityInfo);

hgmlReturn_t hgmlDeviceGetPgpuMetadataString(hgmlDevice_t device, char *pgpuMetadata, unsigned int *bufferSize);

hgmlReturn_t hgmlDeviceGetVgpuSchedulerLog(hgmlDevice_t device, hgmlVgpuSchedulerLog_t *pSchedulerLog);

hgmlReturn_t hgmlDeviceGetVgpuSchedulerState(hgmlDevice_t device, hgmlVgpuSchedulerGetState_t *pSchedulerState);

hgmlReturn_t hgmlDeviceGetVgpuSchedulerCapabilities(hgmlDevice_t device, hgmlVgpuSchedulerCapabilities_t *pCapabilities);

hgmlReturn_t hgmlDeviceSetVgpuSchedulerState(hgmlDevice_t device, hgmlVgpuSchedulerSetState_t *pSchedulerState);

hgmlReturn_t hgmlGetVgpuVersion(hgmlVgpuVersion_t *supported, hgmlVgpuVersion_t *current);

hgmlReturn_t hgmlSetVgpuVersion(hgmlVgpuVersion_t *vgpuVersion);

hgmlReturn_t hgmlDeviceGetVgpuUtilization(hgmlDevice_t device, unsigned long long lastSeenTimeStamp,
                                                  hgmlValueType_t *sampleValType, unsigned int *vgpuInstanceSamplesCount,
                                                  hgmlVgpuInstanceUtilizationSample_t *utilizationSamples);

hgmlReturn_t hgmlDeviceGetVgpuProcessUtilization(hgmlDevice_t device, unsigned long long lastSeenTimeStamp,
                                                         unsigned int *vgpuProcessSamplesCount,
                                                         hgmlVgpuProcessUtilizationSample_t *utilizationSamples);

hgmlReturn_t hgmlVgpuInstanceGetAccountingMode(hgmlVgpuInstance_t vgpuInstance, hgmlEnableState_t *mode);

hgmlReturn_t hgmlVgpuInstanceGetAccountingPids(hgmlVgpuInstance_t vgpuInstance, unsigned int *count, unsigned int *pids);

hgmlReturn_t hgmlVgpuInstanceGetAccountingStats(hgmlVgpuInstance_t vgpuInstance, unsigned int pid, hgmlAccountingStats_t *stats);

hgmlReturn_t hgmlVgpuInstanceClearAccountingPids(hgmlVgpuInstance_t vgpuInstance);

hgmlReturn_t hgmlVgpuInstanceGetLicenseInfo_v2(hgmlVgpuInstance_t vgpuInstance, hgmlVgpuLicenseInfo_t *licenseInfo);

typedef struct hgmlBlacklistDeviceInfo_t
{
    hgmlPciInfo_t pciInfo;
    char uuid[HGML_DEVICE_UUID_BUFFER_SIZE];
} hgmlBlacklistDeviceInfo_t;

typedef struct hgmlExcludedDeviceInfo_st
{
    hgmlPciInfo_t pciInfo;
    char uuid[HGML_DEVICE_UUID_BUFFER_SIZE];
} hgmlExcludedDeviceInfo_t;

hgmlReturn_t hgmlGetExcludedDeviceCount(unsigned int *deviceCount);

hgmlReturn_t hgmlGetExcludedDeviceInfoByIndex(unsigned int index, hgmlExcludedDeviceInfo_t *info);

#define HGML_DEVICE_MIG_DISABLE 0x0

#define HGML_DEVICE_MIG_ENABLE 0x1

#define HGML_GPU_INSTANCE_PROFILE_1_SLICE      0x0
#define HGML_GPU_INSTANCE_PROFILE_2_SLICE      0x1
#define HGML_GPU_INSTANCE_PROFILE_3_SLICE      0x2
#define HGML_GPU_INSTANCE_PROFILE_4_SLICE      0x3
#define HGML_GPU_INSTANCE_PROFILE_7_SLICE      0x4
#define HGML_GPU_INSTANCE_PROFILE_8_SLICE      0x5
#define HGML_GPU_INSTANCE_PROFILE_6_SLICE      0x6

#define HGML_GPU_INSTANCE_PROFILE_1_SLICE_REV1 0x7
#define HGML_GPU_INSTANCE_PROFILE_2_SLICE_REV1 0x8
#define HGML_GPU_INSTANCE_PROFILE_1_SLICE_REV2 0x9
#define HGML_GPU_INSTANCE_PROFILE_1_SLICE_GFX      0x0A
#define HGML_GPU_INSTANCE_PROFILE_2_SLICE_GFX      0x0B
#define HGML_GPU_INSTANCE_PROFILE_4_SLICE_GFX      0x0C
#define HGML_GPU_INSTANCE_PROFILE_1_SLICE_NO_ME    0x0D
#define HGML_GPU_INSTANCE_PROFILE_2_SLICE_NO_ME    0x0E
#define HGML_GPU_INSTANCE_PROFILE_1_SLICE_ALL_ME   0x0F
#define HGML_GPU_INSTANCE_PROFILE_2_SLICE_ALL_ME   0x10

#define HGML_GPU_INSTANCE_PROFILE_2_CE         0x50
#define HGML_GPU_INSTANCE_PROFILE_4_CE         0x51
#define HGML_GPU_INSTANCE_PROFILE_8_CE         0x52
#define HGML_GPU_INSTANCE_PROFILE_16_CE        0x53
#define HGML_GPU_INSTANCE_PROFILE_14_CE        0x54

#define HGML_GPU_INSTANCE_PROFILE_COUNT        0x55

#define HGML_GPU_INSTANCE_PROFILE_CAPS_P2P     0x1
#define HGML_GPU_INTSTANCE_PROFILE_CAPS_P2P    0x1
#define HGML_GPU_INSTANCE_PROFILE_CAPS_GFX     0x2

typedef struct hgmlGpuInstancePlacement_st
{
    unsigned int start;
    unsigned int size;
} hgmlGpuInstancePlacement_t;

typedef struct hgmlGpuInstanceProfileInfo_st
{
    unsigned int id;
    unsigned int isP2pSupported;
    unsigned int sliceCount;
    unsigned int instanceCount;
    unsigned int multiprocessorCount;
    unsigned int copyEngineCount;
    unsigned int decoderCount;
    unsigned int encoderCount;
    unsigned int jpegCount;
    unsigned int ofaCount;
    unsigned long long memorySizeMB;
} hgmlGpuInstanceProfileInfo_t;

typedef struct hgmlGpuInstanceProfileInfo_v2_st
{
    unsigned int version;
    unsigned int id;
    unsigned int isP2pSupported;
    unsigned int sliceCount;
    unsigned int instanceCount;
    unsigned int multiprocessorCount;
    unsigned int copyEngineCount;
    unsigned int decoderCount;
    unsigned int encoderCount;
    unsigned int jpegCount;
    unsigned int ofaCount;
    unsigned long long memorySizeMB;
    char name[HGML_DEVICE_NAME_V2_BUFFER_SIZE];
} hgmlGpuInstanceProfileInfo_v2_t;

#define hgmlGpuInstanceProfileInfo_v2 HGML_STRUCT_VERSION(GpuInstanceProfileInfo, 2)

typedef struct hgmlGpuInstanceProfileInfo_v3_st
{
    unsigned int version;
    unsigned int id;
    unsigned int sliceCount;
    unsigned int instanceCount;
    unsigned int multiprocessorCount;
    unsigned int copyEngineCount;
    unsigned int decoderCount;
    unsigned int encoderCount;
    unsigned int jpegCount;
    unsigned int ofaCount;
    unsigned long long memorySizeMB;
    char name[HGML_DEVICE_NAME_V2_BUFFER_SIZE];
    unsigned int capabilities;
} hgmlGpuInstanceProfileInfo_v3_t;

#define hgmlGpuInstanceProfileInfo_v3 HGML_STRUCT_VERSION(GpuInstanceProfileInfo, 3)

typedef struct hgmlGpuInstanceInfo_st
{
    hgmlDevice_t device;
    unsigned int id;
    unsigned int profileId;
    hgmlGpuInstancePlacement_t placement;
} hgmlGpuInstanceInfo_t;

typedef struct hgmlGpuInstance_st* hgmlGpuInstance_t;

#define HGML_COMPUTE_INSTANCE_PROFILE_1_SLICE       0x0
#define HGML_COMPUTE_INSTANCE_PROFILE_2_SLICE       0x1
#define HGML_COMPUTE_INSTANCE_PROFILE_3_SLICE       0x2
#define HGML_COMPUTE_INSTANCE_PROFILE_4_SLICE       0x3
#define HGML_COMPUTE_INSTANCE_PROFILE_7_SLICE       0x4
#define HGML_COMPUTE_INSTANCE_PROFILE_8_SLICE       0x5
#define HGML_COMPUTE_INSTANCE_PROFILE_6_SLICE       0x6
#define HGML_COMPUTE_INSTANCE_PROFILE_1_SLICE_REV1  0x7

#define HGML_COMPUTE_INSTANCE_PROFILE_1_CU          0x8
#define HGML_COMPUTE_INSTANCE_PROFILE_2_CU          0x9
#define HGML_COMPUTE_INSTANCE_PROFILE_3_CU          0xa

#define HGML_COMPUTE_INSTANCE_PROFILE_1_CE          0xb
#define HGML_COMPUTE_INSTANCE_PROFILE_2_CE          0xc
#define HGML_COMPUTE_INSTANCE_PROFILE_3_CE          0xd
#define HGML_COMPUTE_INSTANCE_PROFILE_4_CE          0xe
#define HGML_COMPUTE_INSTANCE_PROFILE_5_CE          0xf
#define HGML_COMPUTE_INSTANCE_PROFILE_6_CE          0x10
#define HGML_COMPUTE_INSTANCE_PROFILE_7_CE          0x11
#define HGML_COMPUTE_INSTANCE_PROFILE_8_CE          0x12
#define HGML_COMPUTE_INSTANCE_PROFILE_9_CE          0x13
#define HGML_COMPUTE_INSTANCE_PROFILE_10_CE         0x14
#define HGML_COMPUTE_INSTANCE_PROFILE_11_CE         0x15
#define HGML_COMPUTE_INSTANCE_PROFILE_12_CE         0x16
#define HGML_COMPUTE_INSTANCE_PROFILE_13_CE         0x17
#define HGML_COMPUTE_INSTANCE_PROFILE_14_CE         0x18
#define HGML_COMPUTE_INSTANCE_PROFILE_15_CE         0x19
#define HGML_COMPUTE_INSTANCE_PROFILE_16_CE         0x1a

#define HGML_COMPUTE_INSTANCE_PROFILE_COUNT         0x1b

#define HGML_COMPUTE_INSTANCE_ENGINE_PROFILE_SHARED 0x0
#define HGML_COMPUTE_INSTANCE_ENGINE_PROFILE_COUNT  0x1

typedef struct hgmlComputeInstancePlacement_st
{
    unsigned int start;
    unsigned int size;
} hgmlComputeInstancePlacement_t;

typedef struct hgmlComputeInstanceProfileInfo_st
{
    unsigned int id;
    unsigned int sliceCount;
    unsigned int instanceCount;
    unsigned int multiprocessorCount;
    unsigned int sharedCopyEngineCount;
    unsigned int sharedDecoderCount;
    unsigned int sharedEncoderCount;
    unsigned int sharedJpegCount;
    unsigned int sharedOfaCount;
} hgmlComputeInstanceProfileInfo_t;

typedef struct hgmlComputeInstanceProfileInfo_v2_st
{
    unsigned int version;
    unsigned int id;
    unsigned int sliceCount;
    unsigned int instanceCount;
    unsigned int multiprocessorCount;
    unsigned int sharedCopyEngineCount;
    unsigned int sharedDecoderCount;
    unsigned int sharedEncoderCount;
    unsigned int sharedJpegCount;
    unsigned int sharedOfaCount;
    char name[HGML_DEVICE_NAME_V2_BUFFER_SIZE];
} hgmlComputeInstanceProfileInfo_v2_t;

#define hgmlComputeInstanceProfileInfo_v2 HGML_STRUCT_VERSION(ComputeInstanceProfileInfo, 2)

typedef struct hgmlComputeInstanceProfileInfo_v3_st
{
    unsigned int version;
    unsigned int id;
    unsigned int sliceCount;
    unsigned int instanceCount;
    unsigned int multiprocessorCount;
    unsigned int sharedCopyEngineCount;
    unsigned int sharedDecoderCount;
    unsigned int sharedEncoderCount;
    unsigned int sharedJpegCount;
    unsigned int sharedOfaCount;
    char name[HGML_DEVICE_NAME_V2_BUFFER_SIZE];
    unsigned int capabilities;
} hgmlComputeInstanceProfileInfo_v3_t;

#define hgmlComputeInstanceProfileInfo_v3 HGML_STRUCT_VERSION(ComputeInstanceProfileInfo, 3)

typedef struct hgmlComputeInstanceInfo_st
{
    hgmlDevice_t device;
    hgmlGpuInstance_t gpuInstance;
    unsigned int id;
    unsigned int profileId;
    hgmlComputeInstancePlacement_t placement;
} hgmlComputeInstanceInfo_t;

typedef struct hgmlComputeInstance_st* hgmlComputeInstance_t;

hgmlReturn_t hgmlDeviceSetMigMode(hgmlDevice_t device, unsigned int mode, hgmlReturn_t *activationStatus);

hgmlReturn_t hgmlDeviceGetMigMode(hgmlDevice_t device, unsigned int *currentMode, unsigned int *pendingMode);

hgmlReturn_t hgmlDeviceGetGpuInstanceProfileInfo(hgmlDevice_t device, unsigned int profile,
                                                         hgmlGpuInstanceProfileInfo_t *info);

hgmlReturn_t hgmlDeviceGetGpuInstancePossiblePlacements(hgmlDevice_t device, unsigned int profileId,
                                                                hgmlGpuInstancePlacement_t *placements,
                                                                unsigned int *count);

hgmlReturn_t hgmlDeviceGetGpuInstanceProfileInfoV(hgmlDevice_t device, unsigned int profile,
                                                          hgmlGpuInstanceProfileInfo_v2_t *info);

hgmlReturn_t hgmlDeviceGetGpuInstancePossiblePlacements_v2(hgmlDevice_t device, unsigned int profileId,
                                                                   hgmlGpuInstancePlacement_t *placements,
                                                                   unsigned int *count);

hgmlReturn_t hgmlDeviceGetGpuInstanceRemainingCapacity(hgmlDevice_t device, unsigned int profileId,
                                                               unsigned int *count);

hgmlReturn_t hgmlDeviceCreateGpuInstance(hgmlDevice_t device, unsigned int profileId,
                                                 hgmlGpuInstance_t *gpuInstance);

hgmlReturn_t hgmlDeviceCreateGpuInstanceWithPlacement(hgmlDevice_t device, unsigned int profileId,
                                                              const hgmlGpuInstancePlacement_t *placement,
                                                              hgmlGpuInstance_t *gpuInstance);

hgmlReturn_t hgmlGpuInstanceDestroy(hgmlGpuInstance_t gpuInstance);

hgmlReturn_t hgmlDeviceGetGpuInstances(hgmlDevice_t device, unsigned int profileId,
                                               hgmlGpuInstance_t *gpuInstances, unsigned int *count);

hgmlReturn_t hgmlDeviceGetGpuInstanceById(hgmlDevice_t device, unsigned int id, hgmlGpuInstance_t *gpuInstance);

hgmlReturn_t hgmlGpuInstanceGetInfo(hgmlGpuInstance_t gpuInstance, hgmlGpuInstanceInfo_t *info);

hgmlReturn_t hgmlGpuInstanceGetComputeInstanceProfileInfo(hgmlGpuInstance_t gpuInstance, unsigned int profile,
                                                                  unsigned int engProfile,
                                                                  hgmlComputeInstanceProfileInfo_t *info);

hgmlReturn_t hgmlGpuInstanceGetComputeInstanceProfileInfoV(hgmlGpuInstance_t gpuInstance, unsigned int profile,
                                                                   unsigned int engProfile,
                                                                   hgmlComputeInstanceProfileInfo_v2_t *info);

hgmlReturn_t hgmlGpuInstanceGetComputeInstanceRemainingCapacity(hgmlGpuInstance_t gpuInstance,
                                                                        unsigned int profileId, unsigned int *count);

hgmlReturn_t hgmlGpuInstanceGetComputeInstancePossiblePlacements(hgmlGpuInstance_t gpuInstance,
                                                                         unsigned int profileId,
                                                                         hgmlComputeInstancePlacement_t *placements,
                                                                         unsigned int *count);

hgmlReturn_t hgmlGpuInstanceCreateComputeInstance(hgmlGpuInstance_t gpuInstance, unsigned int profileId,
                                                          hgmlComputeInstance_t *computeInstance);

hgmlReturn_t hgmlGpuInstanceCreateComputeInstanceWithPlacement(hgmlGpuInstance_t gpuInstance, unsigned int profileId,
                                                                       const hgmlComputeInstancePlacement_t *placement,
                                                                       hgmlComputeInstance_t *computeInstance);

hgmlReturn_t hgmlComputeInstanceDestroy(hgmlComputeInstance_t computeInstance);

hgmlReturn_t hgmlGpuInstanceGetComputeInstances(hgmlGpuInstance_t gpuInstance, unsigned int profileId,
                                                        hgmlComputeInstance_t *computeInstances, unsigned int *count);

hgmlReturn_t hgmlGpuInstanceGetComputeInstanceById(hgmlGpuInstance_t gpuInstance, unsigned int id,
                                                           hgmlComputeInstance_t *computeInstance);

hgmlReturn_t hgmlComputeInstanceGetInfo_v2(hgmlComputeInstance_t computeInstance, hgmlComputeInstanceInfo_t *info);

hgmlReturn_t hgmlDeviceIsMigDeviceHandle(hgmlDevice_t device, unsigned int *isMigDevice);

hgmlReturn_t hgmlDeviceGetGpuInstanceId(hgmlDevice_t device, unsigned int *id);

hgmlReturn_t hgmlDeviceGetComputeInstanceId(hgmlDevice_t device, unsigned int *id);

hgmlReturn_t hgmlDeviceGetMaxMigDeviceCount(hgmlDevice_t device, unsigned int *count);

hgmlReturn_t hgmlDeviceGetMigDeviceHandleByIndex(hgmlDevice_t device, unsigned int index,
                                                         hgmlDevice_t *migDevice);

hgmlReturn_t hgmlDeviceGetDeviceHandleFromMigDeviceHandle(hgmlDevice_t migDevice, hgmlDevice_t *device);

typedef enum
{
    HGML_GPM_METRIC_GRAPHICS_UTIL               = 1,
    HGML_GPM_METRIC_SM_UTIL                     = 2,
    HGML_GPM_METRIC_SM_OCCUPANCY                = 3,
    HGML_GPM_METRIC_INTEGER_UTIL                = 4,
    HGML_GPM_METRIC_ANY_TENSOR_UTIL             = 5,
    HGML_GPM_METRIC_DFMA_TENSOR_UTIL            = 6,
    HGML_GPM_METRIC_HMMA_TENSOR_UTIL            = 7,
    HGML_GPM_METRIC_IMMA_TENSOR_UTIL            = 9,
    HGML_GPM_METRIC_DRAM_BW_UTIL                = 10,
    HGML_GPM_METRIC_FP64_UTIL                   = 11,
    HGML_GPM_METRIC_FP32_UTIL                   = 12,
    HGML_GPM_METRIC_FP16_UTIL                   = 13,
    HGML_GPM_METRIC_PCIE_TX_PER_SEC             = 20,
    HGML_GPM_METRIC_PCIE_RX_PER_SEC             = 21,
    HGML_GPM_METRIC_HGDEC_0_UTIL                = 30,
    HGML_GPM_METRIC_HGDEC_1_UTIL                = 31,
    HGML_GPM_METRIC_HGDEC_2_UTIL                = 32,
    HGML_GPM_METRIC_HGDEC_3_UTIL                = 33,
    HGML_GPM_METRIC_HGDEC_4_UTIL                = 34,
    HGML_GPM_METRIC_HGDEC_5_UTIL                = 35,
    HGML_GPM_METRIC_HGDEC_6_UTIL                = 36,
    HGML_GPM_METRIC_HGDEC_7_UTIL                = 37,
    HGML_GPM_METRIC_HGJPG_0_UTIL                = 40,
    HGML_GPM_METRIC_HGJPG_1_UTIL                = 41,
    HGML_GPM_METRIC_HGJPG_2_UTIL                = 42,
    HGML_GPM_METRIC_HGJPG_3_UTIL                = 43,
    HGML_GPM_METRIC_HGJPG_4_UTIL                = 44,
    HGML_GPM_METRIC_HGJPG_5_UTIL                = 45,
    HGML_GPM_METRIC_HGJPG_6_UTIL                = 46,
    HGML_GPM_METRIC_HGJPG_7_UTIL                = 47,
    HGML_GPM_METRIC_HGOFA_0_UTIL                = 50,
    HGML_GPM_METRIC_ICNLINK_TOTAL_RX_PER_SEC    = 60,
    HGML_GPM_METRIC_ICNLINK_TOTAL_TX_PER_SEC    = 61,
    HGML_GPM_METRIC_ICNLINK_L0_RX_PER_SEC       = 62,
    HGML_GPM_METRIC_ICNLINK_L0_TX_PER_SEC       = 63,
    HGML_GPM_METRIC_ICNLINK_L1_RX_PER_SEC       = 64,
    HGML_GPM_METRIC_ICNLINK_L1_TX_PER_SEC       = 65,
    HGML_GPM_METRIC_ICNLINK_L2_RX_PER_SEC       = 66,
    HGML_GPM_METRIC_ICNLINK_L2_TX_PER_SEC       = 67,
    HGML_GPM_METRIC_ICNLINK_L3_RX_PER_SEC       = 68,
    HGML_GPM_METRIC_ICNLINK_L3_TX_PER_SEC       = 69,
    HGML_GPM_METRIC_ICNLINK_L4_RX_PER_SEC       = 70,
    HGML_GPM_METRIC_ICNLINK_L4_TX_PER_SEC       = 71,
    HGML_GPM_METRIC_ICNLINK_L5_RX_PER_SEC       = 72,
    HGML_GPM_METRIC_ICNLINK_L5_TX_PER_SEC       = 73,
    HGML_GPM_METRIC_ICNLINK_L6_RX_PER_SEC       = 74,
    HGML_GPM_METRIC_ICNLINK_L6_TX_PER_SEC       = 75,
    HGML_GPM_METRIC_ICNLINK_L7_RX_PER_SEC       = 76,
    HGML_GPM_METRIC_ICNLINK_L7_TX_PER_SEC       = 77,
    HGML_GPM_METRIC_ICNLINK_L8_RX_PER_SEC       = 78,
    HGML_GPM_METRIC_ICNLINK_L8_TX_PER_SEC       = 79,
    HGML_GPM_METRIC_ICNLINK_L9_RX_PER_SEC       = 80,
    HGML_GPM_METRIC_ICNLINK_L9_TX_PER_SEC       = 81,
    HGML_GPM_METRIC_ICNLINK_L10_RX_PER_SEC      = 82,
    HGML_GPM_METRIC_ICNLINK_L10_TX_PER_SEC      = 83,
    HGML_GPM_METRIC_ICNLINK_L11_RX_PER_SEC      = 84,
    HGML_GPM_METRIC_ICNLINK_L11_TX_PER_SEC      = 85,
    HGML_GPM_METRIC_ICNLINK_L12_RX_PER_SEC      = 86,
    HGML_GPM_METRIC_ICNLINK_L12_TX_PER_SEC      = 87,
    HGML_GPM_METRIC_ICNLINK_L13_RX_PER_SEC      = 88,
    HGML_GPM_METRIC_ICNLINK_L13_TX_PER_SEC      = 89,
    HGML_GPM_METRIC_ICNLINK_L14_RX_PER_SEC      = 90,
    HGML_GPM_METRIC_ICNLINK_L14_TX_PER_SEC      = 91,
    HGML_GPM_METRIC_ICNLINK_L15_RX_PER_SEC      = 92,
    HGML_GPM_METRIC_ICNLINK_L15_TX_PER_SEC      = 93,
    HGML_GPM_METRIC_ICNLINK_L16_RX_PER_SEC      = 94,
    HGML_GPM_METRIC_ICNLINK_L16_TX_PER_SEC      = 95,
    HGML_GPM_METRIC_ICNLINK_L17_RX_PER_SEC      = 96,
    HGML_GPM_METRIC_ICNLINK_L17_TX_PER_SEC      = 97,

    HGML_GPM_METRIC_KSD_HIT_RATE                = 200,
    HGML_GPM_METRIC_KVD_HIT_RATE                = 201,
    HGML_GPM_METRIC_L2_HIT_RATE                 = 202,
    HGML_GPM_METRIC_LLC_HIT_RATE                = 203,
    /* API-12 library layout: the shipped libhgml.so expects 250 metrics. The
     * API-13 reference header declares 2052; that larger layout is a deliberate
     * re-diff for a future library upgrade, not a silent change here. */
    HGML_GPM_METRIC_MAX                         = 250,
} hgmlGpmMetricId_t;

typedef struct hgmlGpmSample_st* hgmlGpmSample_t;

typedef struct {
    char *shortName;
    char *longName;
    char *unit;
} hgmlGpmMetricMetricInfo_t;

typedef struct
{
    unsigned int               metricId;
    hgmlReturn_t               hgmlReturn;
    double                     value;
    hgmlGpmMetricMetricInfo_t  metricInfo;
} hgmlGpmMetric_t;

typedef struct
{
    unsigned int    version;
    unsigned int    numMetrics;
    hgmlGpmSample_t sample1;
    hgmlGpmSample_t sample2;
    hgmlGpmMetric_t metrics[HGML_GPM_METRIC_MAX];
} hgmlGpmMetricsGet_t;

#define HGML_GPM_METRICS_GET_VERSION 1

typedef struct
{
    unsigned int version;
    unsigned int isSupportedDevice;
} hgmlGpmSupport_t;

#define HGML_GPM_SUPPORT_VERSION 2

hgmlReturn_t hgmlGpmMetricsGet(hgmlGpmMetricsGet_t *metricsGet);

hgmlReturn_t hgmlGpmSampleFree(hgmlGpmSample_t gpmSample);

hgmlReturn_t hgmlGpmSampleAlloc(hgmlGpmSample_t *gpmSample);

hgmlReturn_t hgmlGpmSampleGet(hgmlDevice_t device, hgmlGpmSample_t gpmSample);

hgmlReturn_t hgmlGpmMigSampleGet(hgmlDevice_t device, unsigned int gpuInstanceId, hgmlGpmSample_t gpmSample);

hgmlReturn_t hgmlGpmQueryDeviceSupport(hgmlDevice_t device, hgmlGpmSupport_t *gpmSupport);

hgmlReturn_t hgmlGpmQueryIfStreamingEnabled(hgmlDevice_t device, unsigned int *state);

hgmlReturn_t hgmlGpmSetStreamingEnabled(hgmlDevice_t device, unsigned int state);

#define HGML_ICNLINK_POWER_STATE_HIGH_SPEED    0x0
#define HGML_ICNLINK_POWER_STATE_LOW           0x1

#define HGML_ICNLINK_LOW_POWER_THRESHOLD_MIN   0x1
#define HGML_ICNLINK_LOW_POWER_THRESHOLD_MAX   0x1FFF
#define HGML_ICNLINK_LOW_POWER_THRESHOLD_RESET 0xFFFFFFFF

typedef struct hgmlIcnLinkPowerThres_st
{
    unsigned int lowPwrThreshold;
} hgmlIcnLinkPowerThres_t;

hgmlReturn_t hgmlDeviceSetIcnLinkDeviceLowPowerThreshold(hgmlDevice_t device, hgmlIcnLinkPowerThres_t *info);

hgmlReturn_t hgmlSystemSetIcnLinkBwMode(unsigned int icnLinkBwMode);

hgmlReturn_t hgmlSystemGetIcnLinkBwMode(unsigned int *icnLinkBwMode);

hgmlReturn_t hgmlDeviceSetPowerManagementLimit_v2(hgmlDevice_t device, hgmlPowerValue_v2_t *powerValue);

hgmlReturn_t hgmlInit(void);
hgmlReturn_t hgmlDeviceGetCount(unsigned int *deviceCount);
hgmlReturn_t hgmlDeviceGetHandleByIndex(unsigned int index, hgmlDevice_t *device);
hgmlReturn_t hgmlDeviceGetHandleByPciBusId(const char *pciBusId, hgmlDevice_t *device);
hgmlReturn_t hgmlDeviceGetPciInfo(hgmlDevice_t device, hgmlPciInfo_t *pci);
hgmlReturn_t hgmlDeviceGetIcnLinkRemotePciInfo(hgmlDevice_t device, unsigned int link, hgmlPciInfo_t *pci);
hgmlReturn_t hgmlDeviceRemoveGpu(hgmlPciInfo_t *pciInfo);
hgmlReturn_t hgmlEventSetWait(hgmlEventSet_t set, hgmlEventData_t * data, unsigned int timeoutms);
hgmlReturn_t hgmlDeviceGetAttributes(hgmlDevice_t device, hgmlDeviceAttributes_t *attributes);
hgmlReturn_t hgmlComputeInstanceGetInfo(hgmlComputeInstance_t computeInstance, hgmlComputeInstanceInfo_t *info);
hgmlReturn_t hgmlDeviceGetComputeRunningProcesses(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_v1_t *infos);
hgmlReturn_t hgmlDeviceGetGraphicsRunningProcesses(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_v1_t *infos);
hgmlReturn_t hgmlDeviceGetMPSComputeRunningProcesses(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_v1_t *infos);
hgmlReturn_t hgmlDeviceGetGpuInstancePossiblePlacements(hgmlDevice_t device, unsigned int profileId, hgmlGpuInstancePlacement_t *placements, unsigned int *count);
hgmlReturn_t hgmlVgpuInstanceGetLicenseInfo(hgmlVgpuInstance_t vgpuInstance, hgmlVgpuLicenseInfo_t *licenseInfo);
hgmlReturn_t hgmlDeviceGetPciInfo_v2(hgmlDevice_t device, hgmlPciInfo_t *pci);
hgmlReturn_t hgmlDeviceGetComputeRunningProcesses_v2(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_v2_t *infos);
hgmlReturn_t hgmlDeviceGetGraphicsRunningProcesses_v2(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_v2_t *infos);
hgmlReturn_t hgmlDeviceGetMPSComputeRunningProcesses_v2(hgmlDevice_t device, unsigned int *infoCount, hgmlProcessInfo_v2_t *infos);
hgmlReturn_t hgmlGetBlacklistDeviceCount(unsigned int *deviceCount);
hgmlReturn_t hgmlGetBlacklistDeviceInfoByIndex(unsigned int index, hgmlBlacklistDeviceInfo_t *info);

#ifdef __cplusplus
}
#endif

#endif
