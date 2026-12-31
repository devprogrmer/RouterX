"""Suggest a RouterX roadmap version. No writes, tags, signing or publishing."""
import argparse
import re


def propose(current, stage=None):
    """Advance a final version or a candidate of the same target."""
    match = re.fullmatch(r"(0|[1-9][0-9]*)\.([0-9])\.([0-9])(?:-(alpha|beta|rc)\.([1-9][0-9]*))?", current)
    if not match:
        raise ValueError("Use a canonical RouterX version such as 0.0.1-rc.1")
    major, minor, patch, previous, number = match.groups()
    stages = ("alpha", "beta", "rc", "final")
    if stage is not None and stage not in stages:
        raise ValueError("Unknown release stage")
    if previous:
        if stage is None:
            raise ValueError("Choose a stage explicitly for a candidate")
        if stages.index(stage) < stages.index(previous):
            raise ValueError("Cannot move a candidate backwards")
        target = current.split("-")[0]
    else:
        # RouterX allocates one decimal digit to each of minor and patch.
        target_minor, target_patch = divmod(int(minor) * 10 + int(patch) + 1, 10)
        carry, target_minor = divmod(target_minor, 10)
        target = f"{int(major) + carry}.{target_minor}.{target_patch}"
    if stage in (None, "final"):
        return target
    counter = int(number) + 1 if stage == previous else 1
    return f"{target}-{stage}.{counter}"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("current")
    parser.add_argument("--stage", choices=("alpha", "beta", "rc", "final"))
    args = parser.parse_args()
    try:
        print(propose(args.current, args.stage))
    except ValueError as error:
        parser.error(str(error))
