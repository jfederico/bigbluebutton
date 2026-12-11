import { test } from 'node:test';
import assert from 'node:assert';
import buildRedisMessage from './userUnmuteRequestAnswer';
import { ValidationError } from '../types/ValidationError';

const SESSION = {
  'x-hasura-meetingid': 'meeting-1',
  'x-hasura-userid': 'w_abcdefghijkl',
};

test('userUnmuteRequestAnswer answers for the current user', () => {
  const msg = buildRedisMessage(SESSION, { userId: 'w_abcdefghijkl' });

  assert.strictEqual(msg.eventName, 'UnmuteRequestAnswerEvtMsg');
  assert.deepStrictEqual(msg.routing, { meetingId: 'meeting-1', userId: 'w_abcdefghijkl' });
  assert.deepStrictEqual(msg.body, { userId: 'w_abcdefghijkl' });
});

test('userUnmuteRequestAnswer refuses to answer for another user', () => {
  assert.throws(() => buildRedisMessage(SESSION, { userId: 'w_someoneelse' }), (err: unknown) => {
    assert.ok(err instanceof ValidationError, `expected ValidationError, got ${err}`);
    assert.strictEqual(err.status, 403);
    return true;
  });
});

test('userUnmuteRequestAnswer still requires userId', () => {
  assert.throws(() => buildRedisMessage(SESSION, {}), ValidationError);
});
