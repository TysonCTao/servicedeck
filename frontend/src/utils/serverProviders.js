import { t } from "../i18n";

// Provider labels use getters so they follow the active language. Brand names
// such as AWS or Microsoft Azure keep their original spelling.
export const CLOUD_PROVIDER_GROUPS = [
  {
    get label() { return t("vm.provider.group.domestic"); },
    options: [
      { value: "aliyun", get label() { return t("vm.provider.aliyun"); }, icon: "aliyun" },
      { value: "tencentcloud", get label() { return t("vm.provider.tencentcloud"); }, icon: "tencentcloud" },
      { value: "huaweicloud", get label() { return t("vm.provider.huaweicloud"); }, icon: "huaweicloud" },
      { value: "baiducloud", get label() { return t("vm.provider.baiducloud"); }, icon: "baiducloud" },
      { value: "volcengine", get label() { return t("vm.provider.volcengine"); }, icon: "volcengine" },
    ],
  },
  {
    get label() { return t("vm.provider.group.intl"); },
    options: [
      { value: "aws", label: "AWS", icon: "aws" },
      { value: "azure", label: "Microsoft Azure", icon: "azure" },
      { value: "googlecloud", label: "Google Cloud", icon: "googlecloud" },
      { value: "oraclecloud", label: "Oracle Cloud", icon: "oraclecloud" },
      { value: "ibmcloud", label: "IBM Cloud", icon: "ibmcloud" },
      { value: "digitalocean", label: "DigitalOcean", icon: "digitalocean" },
      { value: "linode", label: "Linode / Akamai", icon: "linode" },
      { value: "vultr", label: "Vultr", icon: "vultr" },
      { value: "hetzner", label: "Hetzner", icon: "hetzner" },
      { value: "ovhcloud", label: "OVHcloud", icon: "ovhcloud" },
      { value: "scaleway", label: "Scaleway", icon: "scaleway" },
    ],
  },
  {
    get label() { return t("vm.provider.group.other"); },
    options: [
      { value: "other", get label() { return t("vm.provider.otherCustom"); }, icon: "server" },
    ],
  },
];

export const CLOUD_PROVIDER_OPTIONS = CLOUD_PROVIDER_GROUPS.flatMap((group) => group.options);
const CLOUD_PROVIDER_BY_VALUE = new Map(CLOUD_PROVIDER_OPTIONS.map((item) => [item.value, item]));

export function cloudProviderLabel(value) {
  const key = String(value || "").trim().toLowerCase();
  if (!key || key === "other") return "";
  return CLOUD_PROVIDER_BY_VALUE.get(key)?.label || "";
}

export function cloudProviderIcon(value) {
  const key = String(value || "").trim().toLowerCase();
  return CLOUD_PROVIDER_BY_VALUE.get(key)?.icon || "server";
}

export function localProviderIcon(provider) {
  switch (String(provider || "").trim().toLowerCase()) {
    case "hyperv":
      return "hyperv";
    case "virtualbox":
      return "virtualbox";
    case "vmware":
      return "vmware";
    case "wsl":
      return "wsl";
    default:
      return "server";
  }
}

export function serverProviderIcon(machine) {
  if (!machine) return "server";
  if (machine.provider === "custom") return cloudProviderIcon(machine.cloudProvider);
  return localProviderIcon(machine.provider);
}
