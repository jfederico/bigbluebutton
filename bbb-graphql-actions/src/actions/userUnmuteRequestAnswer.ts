import { RedisMessage } from '../types';
import {throwErrorIfInvalidInput} from "../imports/validation";
import {ValidationError} from "../types/ValidationError";

export default function buildRedisMessage(sessionVariables: Record<string, unknown>, input: Record<string, unknown>): RedisMessage {
  throwErrorIfInvalidInput(input,
      [
        {name: 'userId', type: 'string', required: true},
      ]
  )

  const eventName = `UnmuteRequestAnswerEvtMsg`;

  const routing = {
    meetingId: sessionVariables['x-hasura-meetingid'] as String,
    userId: sessionVariables['x-hasura-userid'] as String
  };

  // A user answers only their own unmute request.
  if (input.userId !== routing.userId) {
    throw new ValidationError('Permission Denied (not the current user).', 403);
  }

  const header = {
    name: eventName,
    meetingId: routing.meetingId,
    userId: routing.userId
  };

  const body = {
    userId: routing.userId,
  };

  return { eventName, routing, header, body };
}
