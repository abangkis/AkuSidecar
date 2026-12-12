import assert from 'node:assert/strict';
import test from 'node:test';
import { createResourceLifecycle } from '../../../workerassets/shared/resource-lifecycle.mjs';

test('only a confirmed retirement links the next acquisition, once', () => {
  const ids = ['first', 'second', 'third'];
  const lifecycle = createResourceLifecycle(() => ids.shift());
  lifecycle.opened();
  assert.equal(lifecycle.acquired(false), undefined);
  lifecycle.detached();
  lifecycle.opened();
  assert.equal(lifecycle.acquired(false), undefined);
  const previous = lifecycle.current;
  lifecycle.detached();
  lifecycle.retired(previous);
  lifecycle.opened();
  assert.deepEqual(lifecycle.acquired(false), { state: 'cold_resume', id: 'third', previousId: 'second' });
  assert.equal(lifecycle.acquired(false), undefined);
  assert.deepEqual(lifecycle.acquired(true), { state: 'warm_reuse', id: 'third' });
});

test('failure to issue an ID leaves an acquisition unattributed', () => {
  const lifecycle = createResourceLifecycle(() => { throw Error('unavailable'); });
  lifecycle.opened();
  assert.equal(lifecycle.current, undefined);
  assert.equal(lifecycle.acquired(true), undefined);
});
