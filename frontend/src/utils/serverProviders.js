export const CLOUD_PROVIDER_GROUPS = [
  {
    label: "国内云",
    options: [
      { value: "aliyun", label: "阿里云", icon: "aliyun" },
      { value: "tencentcloud", label: "腾讯云", icon: "tencentcloud" },
      { value: "huaweicloud", label: "华为云", icon: "huaweicloud" },
      { value: "baiducloud", label: "百度智能云", icon: "baiducloud" },
      { value: "volcengine", label: "火山引擎", icon: "volcengine" },
    ],
  },
  {
    label: "国际云",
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
    label: "其他",
    options: [
      { value: "other", label: "其他 / 自建服务器", icon: "server" },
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
