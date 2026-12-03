# The "app" build context is the original recipes-api repository (see compose.yaml).

FROM php:8.4-cli AS vendor

RUN apt-get update && apt-get install -y --no-install-recommends unzip
COPY --from=composer:2.9 /usr/bin/composer /usr/bin/composer

WORKDIR /app

COPY --from=app composer.json composer.lock ./
RUN composer install --no-dev --prefer-dist --no-scripts --no-interaction --no-progress

COPY --from=app . .
RUN composer install --no-dev --prefer-dist --classmap-authoritative --no-interaction --no-progress


FROM php:8.4-fpm

RUN apt-get update \
    && apt-get install -y --no-install-recommends nginx supervisor \
    && docker-php-ext-install pdo_mysql opcache \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/* /etc/nginx/sites-enabled /etc/nginx/sites-available \
    && cp "$PHP_INI_DIR/php.ini-production" "$PHP_INI_DIR/php.ini"

COPY --from=app docker/default.conf /etc/nginx/conf.d/default.conf
COPY --from=app docker/supervisord.conf /etc/supervisor/conf.d/supervisord.conf
COPY opcache.ini /usr/local/etc/php/conf.d/opcache.ini
COPY fpm-pool.conf /usr/local/etc/php-fpm.d/zz-bench.conf
COPY --from=vendor --chown=www-data:www-data /app /var/www/html

WORKDIR /var/www/html

EXPOSE 80

# Config is cached at startup so it captures the container's environment.
CMD ["sh", "-c", "php artisan optimize && exec supervisord -c /etc/supervisor/conf.d/supervisord.conf"]
