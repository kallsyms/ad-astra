"""Reuse the exact identity checks against this fresh trace directory."""
import preflight030 as prior


if __name__ == '__main__':
    prior.TRACE = prior.ROOT / 'evidence/server/traces032'
    prior.main()
