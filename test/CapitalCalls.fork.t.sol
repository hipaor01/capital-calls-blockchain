// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Test} from "forge-std/Test.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {CapitalCalls} from "../src/CapitalCalls.sol";

/// @notice Rehearses the whole demo against the contracts deployed on Sepolia, on a local fork.
/// @dev Nothing is sent to Sepolia. Skipped when SEPOLIA_RPC_URL is not set, and once the real demo has
///      opened its first call, because commitments are frozen from then on.
contract CapitalCallsForkTest is Test {
    uint256 private constant UNIT = 1_000_000; // 1 MockUSD in base units

    CapitalCalls private constant FUND = CapitalCalls(0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5);
    address private constant TOKEN = 0x26ef96FDF011a2DBb4110a91606D01B00642a860;
    address private constant MANAGER = 0x418c7694e5492865E3DA08D9345A44C404a1E914;
    address private constant TREASURY = 0x0D383786c11723399B48a9e6aC4c8a61B267b448;
    address private constant INVESTOR_1 = 0x85C17B4d33CC3996D7Fe0896B545c67D3ee75722;
    address private constant INVESTOR_2 = 0xE0e4602176fABB281Ab2b91CC20afAdF6D3A9D0d;

    function test_Fork_FullDemo() public {
        string memory rpcUrl = vm.envOr("SEPOLIA_RPC_URL", string(""));
        vm.skip(bytes(rpcUrl).length == 0, "SEPOLIA_RPC_URL is not set");
        vm.createSelectFork(rpcUrl);
        assertEq(block.chainid, 11155111, "not Sepolia");
        vm.skip(FUND.callCount() != 0, "the demo has already opened a call");

        MockUSD token = MockUSD(TOKEN);
        assertEq(address(FUND.paymentToken()), TOKEN);
        assertEq(FUND.owner(), MANAGER);
        assertEq(FUND.treasury(), TREASURY);
        uint256 treasuryBefore = token.balanceOf(TREASURY);
        uint256 fundBefore = token.balanceOf(address(FUND));

        vm.startPrank(MANAGER);
        token.mint(INVESTOR_1, 20_000 * UNIT);
        token.mint(INVESTOR_2, 10_000 * UNIT);
        FUND.setCommitment(INVESTOR_1, 100_000 * UNIT);
        FUND.setCommitment(INVESTOR_2, 50_000 * UNIT);
        uint256 callId = FUND.openCall(2_000, uint64(block.timestamp + 7 days));
        vm.stopPrank();
        assertEq(callId, 0);

        _approveAndPay(token, INVESTOR_1, callId, 20_000 * UNIT);
        _approveAndPay(token, INVESTOR_2, callId, 10_000 * UNIT);
        assertEq(FUND.withdrawable(), 30_000 * UNIT);

        vm.prank(MANAGER);
        FUND.withdraw(30_000 * UNIT);

        assertEq(token.balanceOf(TREASURY) - treasuryBefore, 30_000 * UNIT);
        assertEq(token.balanceOf(address(FUND)), fundBefore);
        assertEq(FUND.withdrawable(), 0);
    }

    function _approveAndPay(MockUSD token, address investor, uint256 callId, uint256 due) private {
        assertEq(FUND.outstanding(callId, investor), due);
        vm.startPrank(investor);
        token.approve(address(FUND), due);
        FUND.pay(callId, due);
        vm.stopPrank();
        assertEq(FUND.outstanding(callId, investor), 0);
    }
}
