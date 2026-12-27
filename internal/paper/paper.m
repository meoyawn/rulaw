#import <AppKit/AppKit.h>
#import <PDFKit/PDFKit.h>
#import <Vision/Vision.h>

#import "paper.h"

static const CGFloat resolution = 300.0 / 72.0;
// A page with less text is a picture. Scans of Kazan carry a printed line with
// the file number, but the short last page of an ordinary file is not a scan.
static const NSUInteger pictureLimit = 40, printedLine = 250;

static BOOL isScan(PDFDocument *document) {
	NSUInteger pictures = 0;
	for (NSUInteger i = 0; i < document.pageCount; i++) {
		@autoreleasepool {
			if ([document pageAtIndex:i].string.length <= printedLine) pictures++;
		}
	}
	return pictures * 2 > document.pageCount;
}

static void add(NSMutableString *out, NSUInteger page, CGRect box, const char *kind, NSString *text) {
	text = [[text componentsSeparatedByCharactersInSet:NSCharacterSet.newlineCharacterSet] componentsJoinedByString:@" "];
	text = [text stringByReplacingOccurrencesOfString:@"\t" withString:@" "];
	[out appendFormat:@"%lu\t%.4f\t%.4f\t%.4f\t%.4f\t%s\t%@\n", (unsigned long)page,
		box.origin.x, 1 - CGRectGetMaxY(box), box.size.width, box.size.height, kind, text];
}

static void readText(PDFPage *page, NSUInteger number, NSMutableString *out) {
	CGRect bounds = [page boundsForBox:kPDFDisplayBoxCropBox];
	for (PDFSelection *line in [[page selectionForRect:bounds] selectionsByLine]) {
		if (line.string.length == 0) continue;
		CGRect box = [line boundsForPage:page];
		add(out, number, CGRectMake((box.origin.x - bounds.origin.x) / bounds.size.width, (box.origin.y - bounds.origin.y) / bounds.size.height,
			box.size.width / bounds.size.width, box.size.height / bounds.size.height), "text", line.string);
	}
}

static NSError *readScan(PDFPage *page, NSUInteger number, NSMutableString *out) {
	NSImage *image = [page thumbnailOfSize:NSMakeSize([page boundsForBox:kPDFDisplayBoxCropBox].size.width * resolution,
		[page boundsForBox:kPDFDisplayBoxCropBox].size.height * resolution) forBox:kPDFDisplayBoxCropBox];
	CGImageRef pixels = [image CGImageForProposedRect:NULL context:nil hints:nil];
	if (pixels == NULL) return [NSError errorWithDomain:@"paper" code:1 userInfo:@{NSLocalizedDescriptionKey: @"cannot draw the page"}];
	VNRecognizeTextRequest *request = [VNRecognizeTextRequest new];
	request.recognitionLevel = VNRequestTextRecognitionLevelAccurate;
	request.recognitionLanguages = @[@"ru-RU", @"en-US"];
	request.usesLanguageCorrection = YES;
	NSError *error = nil;
	if (![[[VNImageRequestHandler alloc] initWithCGImage:pixels options:@{}] performRequests:@[request] error:&error]) return error;
	for (VNRecognizedTextObservation *found in request.results) {
		VNRecognizedText *best = [found topCandidates:1].firstObject;
		if (best != nil) add(out, number, found.boundingBox, "scan", best.string);
	}
	return nil;
}

char *paper_read(const char *path, unsigned long first, enum paper_mode mode, char **problem) {
	@autoreleasepool {
		PDFDocument *document = [[PDFDocument alloc] initWithURL:[NSURL fileURLWithPath:@(path)]];
		if (document == nil) {
			*problem = strdup("not a readable PDF");
			return NULL;
		}
		NSMutableString *out = [NSMutableString string];
		NSUInteger scanLimit = isScan(document) ? printedLine : pictureLimit;
		for (NSUInteger i = first; i < document.pageCount; i++) {
			@autoreleasepool {
				PDFPage *page = [document pageAtIndex:i];
				if (mode == PAPER_TEXT || (mode == PAPER_MIXED && page.string.length > scanLimit)) {
					readText(page, i, out);
					continue;
				}
				NSError *error = readScan(page, i, out);
				if (error != nil) {
					*problem = strdup([NSString stringWithFormat:@"page %lu: %@", (unsigned long)i + 1, error.localizedDescription].UTF8String);
					return NULL;
				}
			}
		}
		return strdup(out.UTF8String);
	}
}
