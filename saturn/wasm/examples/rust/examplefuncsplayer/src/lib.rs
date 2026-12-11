// Minimal Rust bot for Saturn's WASM pipeline tests.
// Saturn copies the scaffold's WIT into ./wit before building.
wit_bindgen::generate!({
    world: "bot-controller",
    path: "wit",
});

use battlecode::bot_controller::controller as rc;
use battlecode::bot_controller::types::Direction;

const DIRECTIONS: [Direction; 8] = [
    Direction::North,
    Direction::Northeast,
    Direction::East,
    Direction::Southeast,
    Direction::South,
    Direction::Southwest,
    Direction::West,
    Direction::Northwest,
];

struct Bot;

impl Guest for Bot {
    fn init() {}

    fn play_turn() {
        let start = (rc::get_id() + rc::get_round_num()) as usize;
        for i in 0..DIRECTIONS.len() {
            let dir = DIRECTIONS[(start + i) % DIRECTIONS.len()];
            if rc::can_move(dir) {
                let _ = rc::move_(dir);
                break;
            }
        }
    }
}

export!(Bot);
