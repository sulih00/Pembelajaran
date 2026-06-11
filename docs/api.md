# API Endpoint

## Auth

- `POST /api/v1/auth/register-parent`
- `POST /api/v1/auth/login-parent`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`

## Children

- `GET /api/v1/children`
- `POST /api/v1/children`
- `GET /api/v1/children/:childId`
- `PATCH /api/v1/children/:childId`

## Learning tracks

- `GET /api/v1/learning/tracks`
- `GET /api/v1/learning/tracks/:slug/exercises`

## Exercise attempts

- `POST /api/v1/exercise-attempts`
- `POST /api/v1/exercise-attempts/:attemptId/complete`
- `GET /api/v1/children/:childId/exercise-attempts`

## Media

- `POST /api/v1/media/upload`
- `GET /api/v1/media/:mediaId`
- `GET /api/v1/children/:childId/media`

## Rewards

- `GET /api/v1/children/:childId/achievements`
- `POST /api/v1/children/:childId/achievements/grant`

## Dashboard orang tua

- `GET /api/v1/parent-dashboard/summary`
- `GET /api/v1/parent-dashboard/activities`
- `GET /api/v1/parent-dashboard/recommendations`
