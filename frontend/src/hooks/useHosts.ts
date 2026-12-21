import { useCallback, useEffect, useState } from 'react';
import { bridge, type HostDTO, type HostInput } from '../services/bridge';

export function useHosts() {
  const [hosts, setHosts] = useState<HostDTO[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async (q = search) => {
    setLoading(true);
    try {
      const list = await bridge.listHosts(q);
      setHosts(list);
    } finally {
      setLoading(false);
    }
  }, [search]);

  useEffect(() => {
    void refresh(search);
  }, [search, refresh]);

  const create = async (input: HostInput) => {
    const h = await bridge.createHost(input);
    await refresh();
    return h;
  };

  const update = async (id: string, input: HostInput) => {
    const h = await bridge.updateHost(id, input);
    await refresh();
    return h;
  };

  const remove = async (id: string, deleteCredential: boolean) => {
    await bridge.deleteHost(id, deleteCredential);
    await refresh();
  };

  return { hosts, search, setSearch, loading, refresh, create, update, remove };
}