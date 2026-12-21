import { request } from '@/utils/http';

export async function fetchLocalAddresses() {
  const addresses = await request('/ip?all=1');
  if (!Array.isArray(addresses) || !addresses.length || !addresses.every(address =>
    typeof address?.name === 'string' && typeof address.ip === 'string' && address.ip
  )) throw new Error('没有可用的本机 IPv4 地址');
  return addresses;
}
