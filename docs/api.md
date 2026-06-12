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
- `DELETE /api/v1/children/:childId`

## Learning tracks

- `GET /api/v1/learning/tracks`
- `GET /api/v1/learning/tracks/:slug`
- `GET /api/v1/learning/tracks/:slug/exercises`
- `POST /api/v1/learning/tracks`
- `PATCH /api/v1/learning/tracks/:slug`
- `DELETE /api/v1/learning/tracks/:slug`
- `GET /api/v1/learning/exercises/:exerciseId`
- `POST /api/v1/learning/exercises`
- `PATCH /api/v1/learning/exercises/:exerciseId`
- `DELETE /api/v1/learning/exercises/:exerciseId`

## Exercise attempts

- `POST /api/v1/exercise-attempts`
- `GET /api/v1/exercise-attempts/:attemptId`
- `PATCH /api/v1/exercise-attempts/:attemptId`
- `POST /api/v1/exercise-attempts/:attemptId/complete`
- `DELETE /api/v1/exercise-attempts/:attemptId`
- `GET /api/v1/children/:childId/exercise-attempts`

## Media

- `POST /api/v1/media`
- `POST /api/v1/media/upload`
- `GET /api/v1/media/:mediaId`
- `PATCH /api/v1/media/:mediaId`
- `DELETE /api/v1/media/:mediaId`
- `GET /api/v1/children/:childId/media`

## Rewards

- `GET /api/v1/achievements`
- `POST /api/v1/achievements`
- `GET /api/v1/achievements/:achievementId`
- `PATCH /api/v1/achievements/:achievementId`
- `DELETE /api/v1/achievements/:achievementId`
- `GET /api/v1/children/:childId/achievements`
- `POST /api/v1/children/:childId/achievements/grant`
- `DELETE /api/v1/children/:childId/achievements/:achievementId`

## Parent

- `GET /api/v1/parent/profile`
- `PATCH /api/v1/parent/profile`

## Dashboard orang tua

- `GET /api/v1/parent-dashboard/summary`
- `GET /api/v1/parent-dashboard/activities`
- `GET /api/v1/parent-dashboard/recommendations`
