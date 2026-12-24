local service = game:GetService("TestService")
service:RegisterTest("Addition", function()
    assert(1 + 1 == 2)
end, {})

local result = service:RunTestsAsync({})
assert(result.Status == Enum.TestRunStatus.Pass and result.Passed > 0, result.Summary)
return true
