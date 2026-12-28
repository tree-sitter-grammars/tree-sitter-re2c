import XCTest
import SwiftTreeSitter
import TreeSitterRe2c

final class TreeSitterRe2cTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_re2c())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading re2c grammar")
    }
}
