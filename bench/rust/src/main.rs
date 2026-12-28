// The same requests as speed.bx, with tower-http's CorsLayer.
use futures::FutureExt;
use http::{header, HeaderName, HeaderValue, Method, Request, Response};
use std::{convert::Infallible, hint::black_box, time::{Duration, Instant}};
use tower::{Layer, Service, service_fn};
use tower_http::cors::{AllowOrigin, CorsLayer};

fn main() {
    let layer = CorsLayer::new()
        .allow_origin(AllowOrigin::predicate(|o: &HeaderValue, _| {
            let o = o.as_bytes();
            o == b"https://app.example.com" || o == b"https://admin.example.com"
                || (o.starts_with(b"https://") && o.ends_with(b".shops.example.com"))
        }))
        .allow_methods([Method::GET, Method::POST, Method::PUT, Method::DELETE])
        .allow_headers([header::CONTENT_TYPE, HeaderName::from_static("x-shop")])
        .expose_headers([HeaderName::from_static("x-total")])
        .allow_credentials(true)
        .max_age(Duration::from_secs(600));
    let mut server = layer.layer(service_fn(|_: Request<()>| async { Ok::<_, Infallible>(Response::new(())) }));

    let mut measure = |name: &str, method: Method, origin: &str| {
        let make = || {
            let mut r = Request::builder().method(method.clone()).uri("/menu");
            if !origin.is_empty() { r = r.header("origin", origin); }
            if method == Method::OPTIONS {
                r = r.header("access-control-request-method", "PUT").header("access-control-request-headers", "content-type,x-shop");
            }
            r.body(()).unwrap()
        };
        let mut best = Duration::MAX;
        for _ in 0..40 {
            let requests: Vec<_> = (0..5000).map(|_| make()).collect();
            let start = Instant::now();
            for r in requests {
                black_box(server.call(r).now_or_never().unwrap().unwrap());
            }
            best = best.min(start.elapsed());
        }
        println!("rust\t{name}\t{}", best.as_nanos() / 5000);
    };
    measure("The site's own page (no Origin)", Method::GET, "");
    measure("An allowed site", Method::GET, "https://app.example.com");
    measure("An allowed site, by a pattern", Method::GET, "https://laval.shops.example.com");
    measure("Another site", Method::GET, "https://evil.example");
    measure("A preflight", Method::OPTIONS, "https://app.example.com");
}
