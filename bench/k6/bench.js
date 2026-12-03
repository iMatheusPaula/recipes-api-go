import http from 'k6/http';
import exec from 'k6/execution';
import { check } from 'k6';

const APP = __ENV.APP;
const BASE_URL = __ENV.BASE_URL;
const SCENARIO = __ENV.SCENARIO;
const VUS = Number(__ENV.VUS || 50);
const DURATION = __ENV.DURATION || '30s';
const TOKENS = (__ENV.TOKENS || '').split(',').filter(Boolean);

const USERS = 100;
const RECIPES = 100;
// Recipes with no reviews, seeded by seed/review-targets.sql: one per review request.
const FIRST_REVIEW_TARGET = 1001;

const headers = { 'Content-Type': 'application/json', Accept: 'application/json' };

export const options = {
    scenarios: {
        [SCENARIO]: { executor: 'constant-vus', vus: VUS, duration: DURATION },
    },
    // Only status codes are checked, so bodies are dropped to keep k6's own CPU use low.
    discardResponseBodies: true,
    maxRedirects: 0,
    summaryTrendStats: ['avg', 'p(50)', 'p(95)', 'p(99)', 'max'],
};

const scenarios = {
    list() {
        expect(http.get(`${BASE_URL}/api/recipes`, { headers }), 200);
    },

    show() {
        const id = Math.floor(Math.random() * RECIPES) + 1;
        expect(http.get(`${BASE_URL}/api/recipes/${id}`, { headers, tags: { name: 'recipe' } }), 200);
    },

    login() {
        const user = ((exec.vu.idInTest - 1) % USERS) + 1;
        const body = JSON.stringify({ email: `user${user}@bench.test`, password: 'password' });
        expect(http.post(`${BASE_URL}/api/login`, body, { headers }), 200);
    },

    create() {
        const token = TOKENS[(exec.vu.idInTest - 1) % TOKENS.length];
        const body = JSON.stringify({
            name: 'Bolo de cenoura',
            description: 'Bolo fofinho com cobertura de chocolate.',
            ingredients: '3 cenouras, 3 ovos, 2 xícaras de açúcar, 2 xícaras de farinha.',
            instructions: 'Bata tudo no liquidificador e asse por 40 minutos.',
        });
        expect(
            http.post(`${BASE_URL}/api/recipes`, body, { headers: { ...headers, Authorization: `Bearer ${token}` } }),
            201,
        );
    },

    review() {
        const id = FIRST_REVIEW_TARGET + exec.scenario.iterationInTest;
        const body = JSON.stringify({ name: 'Avaliador', rating: 5, comment: 'Ficou ótima!' });
        expect(http.post(`${BASE_URL}/api/recipes/${id}/reviews`, body, { headers, tags: { name: 'reviews' } }), 201);
    },
};

function expect(response, status) {
    check(response, { [`status is ${status}`]: (r) => r.status === status });
}

export default function () {
    scenarios[SCENARIO]();
}

export function handleSummary(data) {
    if (__ENV.WARMUP) {
        return {};
    }

    const duration = data.metrics.http_req_duration.values;
    const checks = data.metrics.checks;
    const result = {
        app: APP,
        scenario: SCENARIO,
        requests: data.metrics.http_reqs.values.count,
        rps: data.metrics.http_reqs.values.rate,
        // Any response other than the expected status, not only 4xx/5xx.
        failed: checks ? 1 - checks.values.rate : 1,
        avg: duration.avg,
        p50: duration['p(50)'],
        p95: duration['p(95)'],
        p99: duration['p(99)'],
        max: duration.max,
    };

    const line = `${APP} ${SCENARIO}: ${result.rps.toFixed(0)} req/s, p95 ${result.p95.toFixed(1)} ms, ${(result.failed * 100).toFixed(2)}% failed\n`;

    return {
        [__ENV.OUT]: JSON.stringify(result, null, 4),
        stdout: line,
    };
}
