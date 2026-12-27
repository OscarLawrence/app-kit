use std::time::{Duration, Instant};

use crate::preferences::Preferences;

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum Phase {
    #[default]
    Focus,
    Break,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum State {
    #[default]
    Idle,
    Running(Instant),
    Paused(Duration),
    Complete,
}

#[derive(Default)]
pub struct Timer {
    pub phase: Phase,
    pub state: State,
}

impl Timer {
    pub fn reconcile(&mut self, now: Instant) {
        if let State::Running(deadline) = self.state
            && now >= deadline
        {
            self.state = State::Complete;
        }
    }

    pub fn toggle(&mut self, now: Instant, preferences: Preferences) {
        let was_running = self.is_running();
        self.reconcile(now);
        self.state = match self.state {
            State::Running(deadline) => State::Paused(deadline - now),
            State::Paused(remaining) => State::Running(now + remaining),
            State::Idle => State::Running(now + preferences.duration(self.phase)),
            State::Complete if was_running => State::Complete,
            State::Complete => {
                self.phase = match self.phase {
                    Phase::Focus => Phase::Break,
                    Phase::Break => Phase::Focus,
                };
                State::Running(now + preferences.duration(self.phase))
            }
        };
    }

    pub fn reset(&mut self) {
        *self = Self::default();
    }

    pub fn is_running(&self) -> bool {
        matches!(self.state, State::Running(_))
    }

    pub fn seconds(&self, now: Instant, preferences: Preferences) -> u64 {
        let remaining = match self.state {
            State::Idle => preferences.duration(self.phase),
            State::Running(deadline) => deadline.saturating_duration_since(now),
            State::Paused(remaining) => remaining,
            State::Complete => Duration::ZERO,
        };
        remaining.as_secs() + u64::from(remaining.subsec_nanos() != 0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn start_pause_resume_and_reset() {
        let preferences = Preferences::default();
        let start = Instant::now();
        let mut timer = Timer::default();
        assert_eq!(timer.state, State::Idle);
        assert_eq!(timer.seconds(start, preferences), 1500);

        timer.toggle(start, preferences);
        let pause = start + Duration::from_millis(12_200);
        timer.toggle(pause, preferences);
        let resume = pause + Duration::from_secs(90);
        assert_eq!(timer.seconds(resume, preferences), 1488);
        timer.toggle(resume, preferences);
        assert_eq!(
            timer.state,
            State::Running(resume + Duration::from_millis(1_487_800))
        );
        assert_eq!(
            timer.seconds(resume + Duration::from_secs(1), preferences),
            1487
        );
        timer.reset();
        assert_eq!(timer.state, State::Idle);
        assert_eq!(timer.seconds(resume, preferences), 1500);
    }

    #[test]
    fn delayed_ticks_use_the_original_deadline() {
        let preferences = Preferences::default();
        let start = Instant::now();
        let mut timer = Timer::default();
        timer.toggle(start, preferences);
        let late_tick = start + Duration::from_millis(91_350);
        timer.reconcile(late_tick);
        assert_eq!(timer.seconds(late_tick, preferences), 1409);
        let deadline = start + Duration::from_secs(1500);
        timer.reconcile(deadline - Duration::from_millis(1));
        assert!(timer.is_running());
        assert_eq!(
            timer.seconds(deadline - Duration::from_millis(1), preferences),
            1
        );
        let after_deadline = deadline + Duration::from_secs(7);
        timer.toggle(after_deadline, preferences);
        assert_eq!(timer.state, State::Complete);
        assert_eq!(timer.seconds(after_deadline, preferences), 0);
        timer.reconcile(after_deadline);
        assert_eq!(timer.state, State::Complete);

        timer.toggle(after_deadline, preferences);
        assert_eq!(timer.phase, Phase::Break);
        assert_eq!(timer.seconds(after_deadline, preferences), 300);
        let break_end = after_deadline + Duration::from_secs(300);
        timer.reconcile(break_end);
        assert_eq!(timer.state, State::Complete);
        timer.toggle(break_end, preferences);
        assert_eq!(timer.phase, Phase::Focus);
        assert_eq!(timer.seconds(break_end, preferences), 1500);
    }
}
