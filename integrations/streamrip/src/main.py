import asyncio
import json
import sys


class MuvultException(Exception):
    pass


async def handle(request):
    text = request.get("echo")
    if not isinstance(text, str):
        raise MuvultException("No echo text provided")
    result = {"text": text}
    return result


async def main():
    while line := await asyncio.to_thread(sys.stdin.readline):
        request = json.loads(line)

        id = request.get("id")
        if id is None:
            response = {"error": "No request id provided"}
            print(json.dumps(response), flush=True)
            continue

        try:
            result = await handle(request)
            response = {"id": id, "result": result}
        except MuvultException as e:
            response = {"id": id, "error": str(e)}

        print(json.dumps(response), flush=True)


if __name__ == "__main__":
    asyncio.run(main())
