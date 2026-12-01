import { describe, expect, it } from 'vitest'

import {
  MAXIMUM_RATING_LEVEL,
  canEvaluateAll,
  canEvaluateApplication,
  countEvaluated,
  countPendingEvaluation,
  evaluateActionLabelKey,
  evaluationErrorLabelKey,
  evaluationStatusLabelKey,
  formatScore,
  hasEvaluationInProgress,
  rankingPosition,
  ratingLabelKey,
  scoreTone,
} from '@/features/jobs/model/applicationRanking'
import { makeApplication, makeEvaluation, makeJob, makePendingEvaluation } from '@/test-utils/factories'

const evaluated = makeApplication({ id: 'a', evaluation: makeEvaluation() })
const pending = makeApplication({ id: 'b', evaluation: makePendingEvaluation() })
const evaluating = makeApplication({
  id: 'c',
  evaluation: makePendingEvaluation({ status: 'evaluating' }),
})
const failed = makeApplication({ id: 'd', evaluation: makePendingEvaluation({ status: 'failed' }) })

describe('rankingPosition', () => {
  it('uses the position in the list for applications that have a score', () => {
    expect(rankingPosition(evaluated, 0)).toBe(1)
    expect(rankingPosition(evaluated, 3)).toBe(4)
  })

  it('has no position without a score', () => {
    expect(rankingPosition(pending, 1)).toBeNull()
  })

  it('keeps the position of a previous score while re-evaluating', () => {
    const reEvaluating = makeApplication({
      evaluation: makeEvaluation({ status: 'evaluating', overall_score: 70 }),
    })

    expect(rankingPosition(reEvaluating, 2)).toBe(3)
  })
})

describe('evaluation counters', () => {
  const applications = [evaluated, pending, evaluating, failed]

  it('counts evaluated applications', () => {
    expect(countEvaluated(applications)).toBe(1)
  })

  it('counts applications waiting for an evaluation (pending and failed)', () => {
    expect(countPendingEvaluation(applications)).toBe(2)
  })

  it('detects an evaluation in progress', () => {
    expect(hasEvaluationInProgress(applications)).toBe(true)
    expect(hasEvaluationInProgress([evaluated, pending])).toBe(false)
  })
})

describe('evaluation permissions', () => {
  it('lets any application be evaluated unless it is already being evaluated', () => {
    expect(canEvaluateApplication(pending)).toBe(true)
    expect(canEvaluateApplication(failed)).toBe(true)
    expect(canEvaluateApplication(evaluated)).toBe(true)
    expect(canEvaluateApplication(evaluating)).toBe(false)
  })

  it('only evaluates all when the job is published and something is waiting', () => {
    const published = makeJob({ status: 'published' })
    const draft = makeJob({ status: 'draft' })

    expect(canEvaluateAll(published, [pending])).toBe(true)
    expect(canEvaluateAll(published, [failed, evaluated])).toBe(true)
    expect(canEvaluateAll(published, [evaluated, evaluating])).toBe(false)
    expect(canEvaluateAll(published, [])).toBe(false)
    expect(canEvaluateAll(draft, [pending])).toBe(false)
  })
})

describe('presentation helpers', () => {
  it('maps statuses and error codes to translation keys', () => {
    expect(evaluationStatusLabelKey('evaluating')).toBe('jobs.evaluation.status.evaluating')
    expect(evaluationErrorLabelKey('EVALUATION_RATE_LIMITED')).toBe(
      'jobs.evaluation.errors.EVALUATION_RATE_LIMITED',
    )
    expect(evaluationErrorLabelKey('SOMETHING_NEW')).toBe('jobs.evaluation.errors.default')
    expect(evaluationErrorLabelKey(null)).toBe('jobs.evaluation.errors.default')
  })

  it('classifies scores into tones', () => {
    expect(scoreTone(92)).toBe('strong')
    expect(scoreTone(70)).toBe('strong')
    expect(scoreTone(55)).toBe('medium')
    expect(scoreTone(40)).toBe('medium')
    expect(scoreTone(12)).toBe('weak')
  })

  it('formats scores with a decimal comma and no trailing zeros', () => {
    expect(formatScore(82.5)).toBe('82,5')
    expect(formatScore(100)).toBe('100')
    expect(formatScore(0)).toBe('0')
    expect(formatScore(66.666)).toBe('66,7')
  })

  it('labels the evaluate action as re-evaluate only for evaluated applications', () => {
    expect(evaluateActionLabelKey(evaluated)).toBe('jobs.applications.ranking.reevaluate')
    expect(evaluateActionLabelKey(pending)).toBe('jobs.applications.ranking.evaluate')
    expect(evaluateActionLabelKey(failed)).toBe('jobs.applications.ranking.evaluate')
  })

  it('knows the new unreadable-resume error', () => {
    expect(evaluationErrorLabelKey('EVALUATION_RESUME_UNREADABLE')).toBe(
      'jobs.evaluation.errors.EVALUATION_RESUME_UNREADABLE',
    )
  })

  it('maps ratings to translation keys and caps the level at 3', () => {
    expect(ratingLabelKey('none')).toBe('jobs.evaluation.rating.none')
    expect(ratingLabelKey('strong')).toBe('jobs.evaluation.rating.strong')
    expect(MAXIMUM_RATING_LEVEL).toBe(3)
  })
})
