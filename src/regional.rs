//! Pure selection over already authenticated offers, in operator priority order.
//! Manual selection is exact. Never silently substitute another endpoint.
pub const SLOTS: usize = 4;

pub fn label(value: &str) -> bool {
    (1..=63).contains(&value.len())
        && value.bytes().enumerate().all(|(i,b)| {
            b.is_ascii_lowercase() || b.is_ascii_digit() || (i > 0 && b"._-".contains(&b))
        })
}

pub fn choose<T>(offers: &[Option<T>; SLOTS], requested: Option<usize>) -> Option<usize> {
    match requested {
        Some(i) => offers.get(i)?.as_ref().map(|_| i),
        None => offers.iter().position(Option::is_some),
    }
}

#[test]
fn automatic_skips_unavailable_but_manual_never_migrates() {
    for mask in 0u8..16 {
        let slots = std::array::from_fn(|i| (mask & (1 << i) != 0).then_some(i));
        assert_eq!(choose(&slots, None), (0..4).find(|i| mask & (1 << i) != 0));
        for i in 0..=4 {
            assert_eq!(choose(&slots, Some(i)), (mask & (1 << i) != 0).then_some(i));
        }
    }
    assert!(label("eu-1"));
    for bad in ["","..","EU","a/b","a b","a\n","é",&"a".repeat(64)] { assert!(!label(bad)); }
}
