// A settings write supersedes reads begun under the previous scheduler policy.
const latest = new WeakMap();

export function schedulerSnapshot(state) {
  const bootstrap = state.bootstrap;
  const status = bootstrap.autoUpdate;
  const request = latest.get(bootstrap);
  return () => state.bootstrap === bootstrap && bootstrap.autoUpdate === status
    && latest.get(bootstrap) === request;
}

export function refreshSchedulerStatus({ state, api, renderAutoUpdateStatus, afterSave = false }) {
  const bootstrap = state.bootstrap;
  const current = latest.get(bootstrap);
  if (!afterSave && current?.promise && current.isCurrent()) return current.promise;

  const request = {};
  latest.set(bootstrap, request);
  request.isCurrent = schedulerSnapshot(state);
  request.promise = (async () => {
    try {
      const { autoUpdate } = await api("/api/auto-update/status");
      if (!request.isCurrent()) return;
      bootstrap.autoUpdate = autoUpdate;
      renderAutoUpdateStatus(autoUpdate);
    } catch (error) {
      if (latest.get(bootstrap) === request && state.bootstrap === bootstrap) {
        globalThis.AkuWebDiagnostics?.issue("auto_update_refresh", error);
      }
    }
  })().finally(() => {
    request.promise = null;
    request.isCurrent = null;
  });
  return request.promise;
}
