import os, sys, json, contextlib, tempfile
data=json.loads(sys.stdin.buffer.read())
with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as home, contextlib.redirect_stdout(sys.stderr):
    os.environ["HERMES_HOME"]=home
    from run_agent import AIAgent
    web=data["web"]
    agent=AIAgent(model=data["model"],provider="custom",api_key="ollama",base_url=data["url"],max_iterations=data["limit"],quiet_mode=True,enabled_toolsets=["web"] if web else [],skip_memory=True,skip_background_review=True,ephemeral_system_prompt=data["system"])
    allowed={"web_search","web_extract"} if web else set()
    agent.tools=[t for t in (agent.tools or []) if t["function"]["name"] in allowed]
    agent.valid_tool_names={t["function"]["name"] for t in agent.tools}
    if web and "web_search" not in agent.valid_tool_names: raise RuntimeError("Web search unavailable")
    result=agent.run_conversation(user_message=data["messages"][-1]["content"],conversation_history=data["messages"][:-1])
    answer=result.get("final_response")
    if not answer or result.get("failed"): raise RuntimeError("Hermes failed")
sys.stdout.buffer.write(json.dumps({"text":answer}).encode())
